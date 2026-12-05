#!/usr/bin/env bash
# Build release archives twice from the clean tree and verify them.
set -uo pipefail
cd /tmp/wt
R=/tmp/artv; rm -rf $R; mkdir -p $R
git status --porcelain | head -3
echo "commit=$(git rev-parse HEAD)" | tee $R/summary.txt
OUT=$R/dist1 bash scripts/build_release.sh > $R/build1.log 2>&1; echo "build1 exit=$?" | tee -a $R/summary.txt
OUT=$R/dist2 bash scripts/build_release.sh > $R/build2.log 2>&1; echo "build2 exit=$?" | tee -a $R/summary.txt
diff $R/dist1/SHA256SUMS $R/dist2/SHA256SUMS && echo "reproducible=yes" | tee -a $R/summary.txt || echo "reproducible=NO" | tee -a $R/summary.txt
(cd $R/dist1 && sha256sum -c SHA256SUMS) > $R/sha_check.txt 2>&1; echo "sha256sum_check exit=$?" | tee -a $R/summary.txt
cat $R/dist1/BUILD_MANIFEST.txt > $R/manifest.txt
ls -l $R/dist1 > $R/listing.txt
mkdir -p $R/x
for a in $R/dist1/baton_*.tar.gz; do tar xzf "$a" -C $R/x; done
for a in $R/dist1/baton_*.zip; do (cd $R/x && unzip -q "$a"); done
for d in $R/x/*/; do
  n=$(basename $d)
  echo "== $n" >> $R/contents.txt; (cd $d && find . -type f | sort) >> $R/contents.txt
  for b in baton batonctl baton.exe batonctl.exe; do [ -f "$d/$b" ] && echo "$n/$b: $(file -b $d/$b | cut -c1-90)" >> $R/filetypes.txt; done
done
$R/x/baton_*_linux_amd64/baton -version | tee -a $R/summary.txt
$R/x/baton_*_linux_amd64/batonctl version | tee -a $R/summary.txt
# leaks: build paths, usernames, credentials
for f in $(find $R/x -type f -name 'baton*' ! -name '*.md'); do
  strings -n 6 "$f" | grep -E "/tmp/wt|/home/|/root/|yashs|BEGIN [A-Z ]*PRIVATE|sk-[A-Za-z0-9]{20}|CsmazUcu" | head -3 | sed "s|^|$(basename $(dirname $f))/$(basename $f): |"
done > $R/leaks.txt; echo "leak_lines=$(wc -l < $R/leaks.txt)" | tee -a $R/summary.txt
for arch in amd64 arm64; do
  GOTOOLCHAIN=go1.26.11 /tmp/gotools/bin126b/govulncheck -mode=binary $R/x/baton_*_linux_${arch}/baton > $R/vuln_bin_$arch.txt 2>&1; echo "govulncheck_binary_$arch exit=$? $(tail -1 $R/vuln_bin_$arch.txt)" | tee -a $R/summary.txt
done
# quick start from the extracted archive
(cd $R/x/baton_*_linux_amd64 && BATON=./baton bash /tmp/wt/scripts/smoke_quickstart.sh) > $R/archive_smoke.txt 2>&1; echo "archive_quickstart_smoke exit=$?" | tee -a $R/summary.txt
