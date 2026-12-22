# The template owns section order. Only descriptive sections use model output.
NR == FNR {
  if (/^## /) {
    section = $0
  } else if (section && NF && !/^<!--/) {
    text[section] = text[section] "    " $0 "\n"
  }
  next
}
/^## / {
  if (previous == "## Проверки") print ""
  previous = $0
  print $0 "\n"
  if ($0 == "## Задача") {
    print "Closes #" issue
  } else if ($0 == "## Изменения" || $0 == "## Сценарии" || $0 == "## Риск") {
    printf "%s", (text[$0] ? text[$0] : "Требуется заполнить вручную.\n")
  } else if ($0 == "## Способ отката") {
    if (base) print "Для исходной серии: `git revert --no-commit " base ".." sha "`, затем проверить и закоммитить откат. После merge отменить merge-коммит через `git revert -m 1 <merge-sha>`.\n"
    else print "Отменить `" sha "` через git revert.\n"
    printf "%s", (text[$0] ? text[$0] : "Проверить оба сценария и необходимость восстановления данных.\n")
  } else if ($0 == "## Решения по замечаниям") {
    print "Ожидается ревью."
  }
  if ($0 != "## Проверки") print ""
  next
}
/^- Head PR:/ { print $0 " `" sha "` (при открытии)"; next }
/^- Команды и результаты:/ { print $0 " `mise run check` — ожидается запуск CI."; next }
/^- / { print $0 " пока нет данных."; next }
/^<!-- После каждого push/ { print; print "" }
