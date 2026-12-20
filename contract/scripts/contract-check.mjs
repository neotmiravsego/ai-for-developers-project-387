import { spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import {
  cpSync,
  existsSync,
  lstatSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  rmSync,
  symlinkSync,
} from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, relative, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '../..')
const generatedPaths = [
  'contract/openapi.yaml',
  'backend/internal/api/api.gen.go',
  'frontend/src/api/generated',
]
const temporaryRoot = mkdtempSync(join(tmpdir(), 'calendar-contract-'))

function copyProjectInputs() {
  mkdirSync(join(temporaryRoot, 'frontend/src/api'), { recursive: true })
  for (const directory of ['contract', 'backend']) {
    cpSync(join(root, directory), join(temporaryRoot, directory), {
      recursive: true,
      filter: (source) =>
        !generatedPaths.includes(relative(root, source).split(sep).join('/')) &&
        !source.includes(`${sep}node_modules`) &&
        !source.includes(`${sep}data${sep}`),
    })
  }
  symlinkSync(
    join(root, 'contract/node_modules'),
    join(temporaryRoot, 'contract/node_modules'),
    'dir',
  )
}

function collectFiles(snapshotRoot, currentPath, files) {
  const stats = lstatSync(currentPath)
  if (stats.isFile()) {
    const relativePath = relative(snapshotRoot, currentPath)
      .split(sep)
      .join('/')
    const digest = createHash('sha256')
      .update(readFileSync(currentPath))
      .digest('hex')
    files.set(relativePath, digest)
    return
  }
  for (const entry of readdirSync(currentPath)) {
    collectFiles(snapshotRoot, join(currentPath, entry), files)
  }
}

function snapshot(snapshotRoot) {
  const files = new Map()
  for (const generatedPath of generatedPaths) {
    const absolutePath = join(snapshotRoot, generatedPath)
    if (existsSync(absolutePath)) {
      collectFiles(snapshotRoot, absolutePath, files)
    }
  }
  return files
}

function reportDrift(before, after) {
  const paths = [...new Set([...before.keys(), ...after.keys()])].sort()
  const drift = []
  for (const path of paths) {
    if (!before.has(path)) {
      drift.push(`missing from worktree: ${path}`)
    } else if (!after.has(path)) {
      drift.push(`unexpected in worktree: ${path}`)
    } else if (before.get(path) !== after.get(path)) {
      drift.push(`changed: ${path}`)
    }
  }
  if (drift.length > 0) {
    console.error(`Contract drift detected:\n${drift.join('\n')}`)
    console.error('Run mise run generate and commit all generated paths.')
    process.exitCode = 1
  } else {
    console.log('Contract artifacts are reproducible and up to date.')
  }
}

try {
  if (!existsSync(join(root, 'contract/node_modules'))) {
    throw new Error('Contract dependencies are missing; run mise run install.')
  }
  copyProjectInputs()
  const before = snapshot(root)
  const generation = spawnSync('bash', ['contract/scripts/generate.sh'], {
    cwd: temporaryRoot,
    env: process.env,
    stdio: 'inherit',
  })
  if (generation.error) {
    throw generation.error
  }
  if (generation.status !== 0) {
    throw new Error(`Generation failed with exit code ${generation.status}.`)
  }
  const after = snapshot(temporaryRoot)
  if (after.size === 0) {
    throw new Error('Generation produced no contract artifacts.')
  }
  reportDrift(before, after)
} catch (error) {
  console.error(error instanceof Error ? error.message : String(error))
  process.exitCode = 1
} finally {
  rmSync(temporaryRoot, { recursive: true, force: true })
}
