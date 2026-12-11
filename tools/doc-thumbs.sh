#!/usr/bin/env bash
# Tạo ảnh bìa (trang 1) cho các PDF trong web/public/upload/document -> thumbs/<tên>.webp, dùng trong trang /upload/document/.
# Cần pdftoppm (poppler-utils) và python3 + Pillow.   Chạy: bash tools/doc-thumbs.sh
set -euo pipefail
R="$(cd "$(dirname "$0")/.." && pwd)/web/public/upload/document"; T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
N=0
for D in "$R" "$R"/*/; do
  D="${D%/}"; case "$(basename "$D")" in thumbs|viewer) continue;; esac
  mkdir -p "$D/thumbs"
for f in "$D"/*.pdf; do
  [ -e "$f" ] || continue
  b="$(basename "$f" .pdf)"
  pdftoppm -f 1 -l 1 -r 80 -png "$f" "$T/$b"
  python3 - "$T" "$b" "$D/thumbs/$b.webp" <<'PY'
import sys,glob
from PIL import Image
t,b,out=sys.argv[1:4]
im=Image.open(sorted(glob.glob(f"{t}/{b}-*.png"))[0]).convert("RGB")
w=520; im=im.resize((w,round(im.height*w/im.width)),Image.LANCZOS)
im.save(out,"WEBP",quality=82)
PY
done
# bảng Excel: tạo bảng HTML để xem trong trang + ảnh bìa
for f in "$D"/*.xlsx; do
  [ -e "$f" ] || continue
  b="$(basename "$f" .xlsx)"
  python3 -I "$(dirname "$0")/doc-sheet.py" "$f" "$D/thumbs/$b.table.html"
  NODE_PATH="$(npm root -g)" node "$(dirname "$0")/doc-sheet-thumb.js" "$D/thumbs/$b.table.html" "$T/$b.png"
  python3 - "$T/$b.png" "$D/thumbs/$b.webp" <<'PY'
import sys
from PIL import Image
Image.open(sys.argv[1]).convert("RGB").save(sys.argv[2], "WEBP", quality=82)
PY
done
  N=$((N + $(ls "$D/thumbs" | wc -l)))
done
echo "xong: $N ảnh bìa"
