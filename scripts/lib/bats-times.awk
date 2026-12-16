# GNU Parallel --joblog followed by the shard manifest on stdin. Never print
# a command, host or path. Reject partial or mismatched data as a whole.
BEGIN { FS = "\t" }
FILENAME != "-" {
  if (FNR == 1) {
    header = ($1 == "Seq" && $4 == "JobRuntime" && $9 == "Command")
    next
  }
  sub(/^ +/, "", $4)
  if (NF != 9 || $1 !~ /^[1-9][0-9]*$/ || $1 in seconds ||
      $4 !~ /^[0-9]+([.][0-9]+)?$/ || $7 != "0" || $8 != "0") bad = 1
  seconds[$1] = $4
  # bats-exec-file takes the suite path immediately before the test list.
  n = split($9, args, / +/)
  if (n < 3) bad = 1
  suite[$1] = args[n-1]
  sub(/^.*\/tests\//, "tests/", suite[$1])
  jobs++
  next
}
{
  if ($0 !~ /^tests\/[a-zA-Z0-9_.-]+[.]bats$/ || seen[$0]++ || suite[FNR] != $0) bad = 1
  files++
}
END {
  if (!header || bad || !files || files != jobs) exit 1
  for (i = 1; i <= files; i++) print "bats-suite-seconds", seconds[i], substr(suite[i], 7)
}
