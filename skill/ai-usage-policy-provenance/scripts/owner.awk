# Exit 0 when a line names a real owner or responsible person, 1 otherwise.
# Placeholders (empty, tbd, todo, none, n/a, tba, unknown, ?) do not count.
{
  i = index($0, ":")
  if (i == 0) next
  key = tolower(substr($0, 1, i - 1))
  if (index(key, "owner") == 0 && index(key, "responsible") == 0) next
  v = tolower(substr($0, i + 1))
  gsub(/^[ \t\r"'*_]+/, "", v)
  gsub(/[ \t\r"'*_]+$/, "", v)
  if (v == "") next
  split(v, w, /[ \t\r]+/)
  f = w[1]
  gsub(/[.,;:()]/, "", f)
  if (f == "" || f == "tbd" || f == "todo" || f == "none" || f == "n/a" || f == "tba" || f == "unknown" || f == "?") next
  found = 1
}
END { exit(found ? 0 : 1) }
