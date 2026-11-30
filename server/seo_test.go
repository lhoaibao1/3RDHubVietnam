package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestSEOFragmentAndSSI(t *testing.T) {
	c := Content{Settings: map[string]string{"seot_san-pham": `A & "B"`, "verify_google": "abc123", "meta_description": "mô tả cũ"}, Faq: []Faq{{Q: Pair{VI: "Hỏi?"}, A: Pair{VI: "Đáp </script>"}}}}
	if f := seoFragment(c, "t", "san-pham", "vi"); !strings.Contains(f, "<title>A &amp; &#34;B&#34;</title>") {
		t.Fatalf("title: %s", f)
	}
	h := Content{Settings: map[string]string{"site_title": "Tên cũ  của web", "meta_description": "dòng 1.\n  dòng 2."}}
	if f := seoFragment(h, "t", "home", "vi"); !strings.Contains(f, "<title>Tên cũ của web</title>") {
		t.Fatalf("trang chủ phải dùng Tiêu đề website khi chưa có tiêu đề riêng: %s", f)
	}
	if f := seoFragment(h, "d", "home", "vi"); !strings.Contains(f, `content="dòng 1. dòng 2."`) {
		t.Fatalf("mô tả phải gộp xuống dòng: %s", f)
	}
	if seoFragment(h, "t", "mo-hinh", "vi") != "" {
		t.Fatal("site_title chỉ áp dụng cho trang chủ")
	}
	if seoFragment(c, "t", "mo-hinh", "vi") != "" || seoFragment(c, "d", "mo-hinh", "vi") != "" {
		t.Fatal("trang chưa sửa phải trả rỗng để dùng bản dựng sẵn")
	}
	if f := seoFragment(c, "d", "home", "vi"); !strings.Contains(f, `content="mô tả cũ"`) {
		t.Fatal("trang chủ dùng meta_description cũ khi chưa có mô tả riêng")
	}
	if f := seoFragment(c, "v", "x", "vi"); f != "<meta name=\"google-site-verification\" content=\"abc123\">\n" {
		t.Fatalf("verify: %q", f)
	}
	if f := seoFragment(c, "l", "hoi-dap", "vi"); !strings.Contains(f, `"FAQPage"`) || strings.Contains(f, "</script>\"") || strings.Count(f, "</script>") != 1 {
		t.Fatalf("faq ld: %s", f)
	}
	page := `<head><!--# block name="st" --><title>Mặc định</title><!--# endblock --><!--# include virtual="/api/seo/t?p=san-pham" stub="st" -->` +
		`<!--# block name="sd" --><meta name="description" content="x"><!--# endblock --><!--# include virtual="/api/seo/d?p=mo-hinh" stub="sd" --></head>`
	out := string(applySSI(c, []byte(page), "vi"))
	if strings.Contains(out, "<!--#") || strings.Contains(out, "Mặc định") || !strings.Contains(out, `<meta name="description" content="x">`) {
		t.Fatalf("ssi: %s", out)
	}
}

func TestCleanVerify(t *testing.T) {
	for in, want := range map[string]string{
		`<meta name="google-site-verification" content="Ab_C-1" />`: "Ab_C-1",
		"xyz123": "xyz123",
		`<meta name='msvalidate.01' content='0FA1B2'>`: "0FA1B2",
	} {
		if got, ok := cleanVerify(in); !ok || got != want {
			t.Fatalf("%s → %q %v", in, got, ok)
		}
	}
	if _, ok := cleanVerify(`"><script>`); ok {
		t.Fatal("mã có ký tự lạ phải bị từ chối")
	}
}

func TestSEOEnglish(t *testing.T) {
	c := Content{Settings: map[string]string{"seot_en_san-pham": "My products", "seot_san-pham": "Sản phẩm của tôi"}}
	if f := seoFragment(c, "t", "san-pham", "en"); !strings.Contains(f, "<title>My products</title>") {
		t.Fatalf("en title: %s", f)
	}
	if f := seoFragment(c, "t", "mo-hinh", "en"); !strings.Contains(f, "How it works") {
		t.Fatalf("en phải có mặc định tiếng Anh dù chưa sửa: %s", f)
	}
	if f := seoFragment(c, "d", "home", "en"); !strings.Contains(f, "affiliate marketing platform") || strings.Contains(f, "tiếp thị") {
		t.Fatalf("en desc: %s", f)
	}
	if f := seoFragment(c, "c", "san-pham", "en"); !strings.Contains(f, `href="https://3rdhubvietnam.tech/en/san-pham"`) || !strings.Contains(f, "en_US") {
		t.Fatalf("canonical en: %s", f)
	}
	if seoFragment(c, "c", "san-pham", "vi") != "" {
		t.Fatal("vi dùng khối dựng sẵn")
	}
	page := `<!--# block name="st" --><title>VI</title><!--# endblock --><!--# include virtual="/api/seo/t?p=san-pham&l=$rh_lg" stub="st" -->`
	if out := string(applySSI(c, []byte(page), "en")); !strings.Contains(out, "My products") {
		t.Fatalf("ssi en: %s", out)
	}
	if out := string(applySSI(Content{}, []byte(page), "vi")); !strings.Contains(out, "<title>VI</title>") {
		t.Fatalf("ssi vi: %s", out)
	}
	for p := range seoDef {
		if seoDef[p].TitleEN == "" || seoDef[p].DescEN == "" {
			t.Fatalf("thiếu mặc định tiếng Anh: %s", p)
		}
	}
}

func TestSEODefaultsInSync(t *testing.T) {
	b, err := os.ReadFile("../web/scripts/seo.json")
	if err != nil {
		t.Skip("không có web/scripts")
	}
	if !bytes.Equal(b, seoDefaultsJSON) {
		t.Fatal("server/seed/seo.json phải giống web/scripts/seo.json (chạy: cp web/scripts/seo.json server/seed/seo.json)")
	}
}

// Mọi loại khối SEO mà prerender sinh ra (t, d, c, v, l) đều phải có đường dẫn: nếu thiếu, nginx SSI chèn chữ lỗi vào trang.
func TestSEORoutesAllKinds(t *testing.T) {
	a := testApp(t)
	for _, k := range []string{"t", "d", "c", "v", "l"} {
		r := do(a, "GET", "3rdhubvietnam.tech", "/api/seo/"+k+"?p=san-pham&l=en", nil, nil)
		if r.code != 200 || strings.Contains(string(r.body), "error") {
			t.Fatalf("/api/seo/%s: %d %s", k, r.code, r.body)
		}
	}
	if r := do(a, "GET", "3rdhubvietnam.tech", "/api/seo/c?p=san-pham&l=en", nil, nil); !strings.Contains(string(r.body), "/en/san-pham") {
		t.Fatalf("canonical en: %s", r.body)
	}
}

func TestSSIEchoStripped(t *testing.T) {
	out := string(applySSI(Content{}, []byte(`<meta name="rh-cc" content='<!--# echo var="http_cf_ipcountry" default="" -->'>`), "vi"))
	if strings.Contains(out, "<!--#") || !strings.Contains(out, `content=''`) {
		t.Fatalf("echo: %s", out)
	}
}

// Trang chi tiết tuyển dụng: SEO riêng theo vị trí (tiêu đề, mô tả, canonical, ảnh chia sẻ, JobPosting); ẩn thì dùng bản chung.
func TestJobSEO(t *testing.T) {
	seoSite = "https://3rdhubvietnam.tech"
	c := Content{Jobs: []Job{
		{ID: "j1", Slug: "business-development", Title: Pair{VI: "Business Development (Out Source)", EN: "Business Development"}, Loc: Pair{VI: "Online"}, Kind: Pair{VI: "Toàn thời gian"},
			Desc: Pair{VI: "**Tìm kiếm** khách hàng.\n\n![x](/uploads/a.webp)\n- Làm việc <b>"}, Banner: "/uploads/b.webp", Posted: "2026-11-30", Deadline: "2026-12-31", Open: true},
		{ID: "j2", Slug: "an", Title: Pair{VI: "Ẩn"}, Open: false},
	}}
	if f := jobSeoFragment(c, "t", "business-development", "vi"); !strings.Contains(f, "<title>Business Development (Out Source) | 3RDHub Vietnam</title>") {
		t.Fatalf("title: %q", f)
	}
	if f := jobSeoFragment(c, "t", "business-development", "en"); !strings.Contains(f, "<title>Business Development | 3RDHub") {
		t.Fatalf("title en: %q", f)
	}
	d := jobSeoFragment(c, "d", "business-development", "vi")
	if !strings.Contains(d, "Tìm kiếm khách hàng.") || strings.Contains(d, "**") || strings.Contains(d, "uploads") || strings.Contains(d, "<b>") {
		t.Fatalf("desc: %q", d)
	}
	if f := jobSeoFragment(c, "c", "business-development", "vi"); !strings.Contains(f, `href="https://3rdhubvietnam.tech/vi/tuyen-dung/business-development"`) {
		t.Fatalf("canonical: %q", f)
	}
	if f := jobSeoFragment(c, "m", "business-development", "vi"); !strings.Contains(f, `content="https://3rdhubvietnam.tech/uploads/b.webp"`) {
		t.Fatalf("og:image: %q", f)
	}
	l := jobSeoFragment(c, "l", "business-development", "vi")
	for _, want := range []string{`"JobPosting"`, `"datePosted":"2026-11-30"`, `"validThrough":"2026-12-31"`, `"FULL_TIME"`} {
		if !strings.Contains(l, want) {
			t.Fatalf("JobPosting thiếu %s: %s", want, l)
		}
	}
	for _, k := range []string{"t", "d", "c", "m", "l"} {
		if jobSeoFragment(c, k, "an", "vi") != "" || jobSeoFragment(c, k, "khong-co", "vi") != "" {
			t.Fatalf("vị trí ẩn/không có phải trả rỗng (kind %s)", k)
		}
	}
	// SEO tuỳ chỉnh trong CMS thắng bản tự động
	c.Jobs[0].SEOTitle = Pair{VI: "Tuyển BD Out Source", EN: "Hiring BD"}
	c.Jobs[0].SEODesc = Pair{VI: "Mô tả riêng"}
	c.Jobs[0].SEOImage = "/uploads/share.png"
	if f := jobSeoFragment(c, "t", "business-development", "vi"); !strings.Contains(f, "<title>Tuyển BD Out Source</title>") {
		t.Fatalf("seo title: %q", f)
	}
	if f := jobSeoFragment(c, "t", "business-development", "en"); !strings.Contains(f, "<title>Hiring BD</title>") {
		t.Fatalf("seo title en: %q", f)
	}
	if f := jobSeoFragment(c, "d", "business-development", "vi"); !strings.Contains(f, `content="Mô tả riêng"`) {
		t.Fatalf("seo desc: %q", f)
	}
	if f := jobSeoFragment(c, "m", "business-development", "vi"); !strings.Contains(f, "/uploads/share.png") || strings.Contains(f, "b.webp") {
		t.Fatalf("seo image: %q", f)
	}
	c.Jobs[0].SEOTitle, c.Jobs[0].SEODesc, c.Jobs[0].SEOImage = Pair{}, Pair{}, ""
	// qua SSI của trang mẫu
	page := `<!--# block name="st" --><title>chung</title><!--# endblock --><!--# include virtual="/api/seo/t?p=tuyen-dung-ct&j=$rh_job&l=$rh_lg" stub="st" -->`
	if out := string(applySSIJob(c, []byte(page), "vi", "business-development")); !strings.Contains(out, "Business Development (Out Source) | 3RDHub") {
		t.Fatalf("applySSIJob: %q", out)
	}
	if out := string(applySSIJob(c, []byte(page), "vi", "khong-co")); !strings.Contains(out, "<title>chung</title>") {
		t.Fatalf("không có vị trí phải giữ bản chung: %q", out)
	}
}
