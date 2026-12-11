#!/usr/bin/env bash
# Tạo ảnh bìa (trang 1) cho các PDF trong web/public/upload/document -> thumbs/<tên>.webp, dùng trong trang /upload/document/.
# Cần pdftoppm (poppler-utils) và python3 + Pillow.   Chạy: bash tools/doc-thumbs.sh
set -euo pipefail
D="$(cd "$(dirname "$0")/.." && pwd)/web/public/upload/document"; mkdir -p "$D/thumbs"; T="$(mktemp -d)"; trap 'rm -rf "$T"' EXIT
for f in "$D"/*.pdf; do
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
echo "xong: $(ls "$D/thumbs" | wc -l) ảnh bìa"
