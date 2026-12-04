# Reads dates as YYYY-MM-DD (run with -F-). Exit 0 when one is a real calendar date, 1 otherwise.
{
  y = $1 + 0
  m = $2 + 0
  d = $3 + 0
  if (m < 1 || m > 12) next
  dim = 31
  if (m == 4 || m == 6 || m == 9 || m == 11) dim = 30
  if (m == 2) {
    dim = 28
    if ((y % 4 == 0 && y % 100 != 0) || y % 400 == 0) dim = 29
  }
  if (d >= 1 && d <= dim) found = 1
}
END { exit(found ? 0 : 1) }
