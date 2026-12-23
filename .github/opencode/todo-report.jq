# Accept only findings grounded in the input and links from the issue index.
def nonblank: type == "string" and test("\\S");

def finding($input_text; $training):
  . as $f |
  type == "object" and has("issue") and
  ([.problem, .impact, .action, .priority, .quote, .source] | all(nonblank)) and
  (.source | test("^.+:[1-9][0-9]*$")) and
  (.quote | test("\\b(TODO|FIXME)\\b"; "i")) and
  any($input_text | split("\n")[];
      startswith($f.source + ":") and (ltrimstr($f.source + ":") | contains($f.quote))) and
  (.issue == null or any($issues[]; .number == $f.issue and .training == $training));

def render:
  . as $f |
  "### \(.source)\n\n> \(.quote)\n\n\(.problem)\n\n\(.impact)\n\nПриоритет — \(.priority)\n\nПредложение — \(.action)\n",
  ($issues[] | select(.number == $f.issue) | "Связанная задача [#\(.number)](\(.html_url)) (\(.state))\n");

if .status != "complete" or (.summary | nonblank | not) or
   (.findings | type != "array") or (has("training") | not)
then error("Incomplete audit") end |
if any(.findings[]; finding($candidates; false) | not)
then error("Unsupported finding") end |
if ($example == "" and .training != null) or
   ($example != "" and (.training | finding($example; true) | not))
then error("Training report mismatch") end |
if .findings == [] and (.summary | contains("Подтверждённых TODO/FIXME не обнаружено") | not)
then error("Missing zero-result confirmation") end |
"Реальных находок — \(.findings | length).\n\n\(.summary)\n",
(.findings[] | render),
(if .training != null then
  "## Учебный пример\n\nВымышленные данные. Дефект приложения не подтверждён.\n",
  (.training | render)
else empty end)
