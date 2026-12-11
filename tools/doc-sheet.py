#!/usr/bin/env python3
"""Đổi một file Excel (.xlsx) thành bảng HTML để xem ngay trong trang /upload/document/ (giữ ô gộp, xuống dòng, in đậm, tỉ lệ %).
Dùng:  python3 -I tools/doc-sheet.py <file.xlsx> <ra.html>"""
import sys, html, openpyxl
from openpyxl.utils import get_column_letter

src, out = sys.argv[1:3]
wb = openpyxl.load_workbook(src, data_only=True)
parts = []
for ws in wb.worksheets:
    if ws.sheet_state != "visible":
        continue
    merged = {}
    skip = set()
    for r in ws.merged_cells.ranges:
        merged[(r.min_row, r.min_col)] = (r.max_row - r.min_row + 1, r.max_col - r.min_col + 1)
        for rr in range(r.min_row, r.max_row + 1):
            for cc in range(r.min_col, r.max_col + 1):
                if (rr, cc) != (r.min_row, r.min_col):
                    skip.add((rr, cc))
    # chỉ lấy vùng có dữ liệu
    maxr = max((c.row for row in ws.iter_rows() for c in row if c.value not in (None, "")), default=0)
    maxc = max((c.column for row in ws.iter_rows() for c in row if c.value not in (None, "")), default=0)
    rows = []
    for r in range(1, maxr + 1):
        tds = []
        for c in range(1, maxc + 1):
            if (r, c) in skip:
                continue
            cell = ws.cell(r, c)
            v = cell.value
            if v is None:
                txt = ""
            elif isinstance(v, float) and "%" in (cell.number_format or ""):
                txt = f"{v*100:g}%"
            elif isinstance(v, float) and v == int(v):
                txt = str(int(v))
            else:
                txt = str(v)
            rs, cs = merged.get((r, c), (1, 1))
            attr = (f' rowspan="{rs}"' if rs > 1 else "") + (f' colspan="{cs}"' if cs > 1 else "")
            tag = "th" if r == 1 else "td"
            cls = ' class="b"' if cell.font and cell.font.b and r > 1 else ""
            tds.append(f"<{tag}{attr}{cls}>{html.escape(txt).replace(chr(10), '<br>')}</{tag}>")
        rows.append("<tr>" + "".join(tds) + "</tr>")
    widths = "".join(f'<col style="width:{max(12, min(ws.column_dimensions[get_column_letter(c)].width or 12, 70)) * 7}px">' for c in range(1, maxc + 1))
    title = f"<h3>{html.escape(ws.title)}</h3>" if len(wb.worksheets) > 1 else ""
    parts.append(f'{title}<table><colgroup>{widths}</colgroup>{"".join(rows)}</table>')
open(out, "w", encoding="utf-8").write("".join(parts))
