package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeTranslate giả lập điểm cuối dịch của Google: trả "EN: " + bản gốc.
func fakeTranslate(t *testing.T) (*httptest.Server, *int) {
	n := new(int)
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		q := r.PostForm.Get("q")
		mu.Lock()
		*n++
		mu.Unlock()
		b, _ := json.Marshal([]any{[]any{[]any{"EN: " + q, q}}, nil, "vi"})
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv, n
}

func TestAutoTranslate(t *testing.T) {
	a := testApp(t)
	srv, calls := fakeTranslate(t)
	a.tr = &translator{client: srv.Client(), url: srv.URL}
	ck := login(t, a)
	h := map[string]string{"Cookie": ck, "X-CMS": "1"}
	put := func(content string) map[string]any {
		r := do(a, "PUT", cms, "/api/admin/content", []byte(`{"content":`+content+`}`), h)
		if r.code != 200 {
			t.Fatalf("lưu %d %s", r.code, r.body)
		}
		return r.json(t)
	}
	ov := func(j map[string]any, k string) map[string]any {
		return j["content"].(map[string]any)["ov"].(map[string]any)[k].(map[string]any)
	}
	// 1) chỉ có tiếng Việt: tự có bản English
	j := put(`{"ov":{"Xin chào":{"vi":"Chào bạn {{company_name}}"}}}`)
	o := ov(j, "Xin chào")
	if o["en"] != "EN: Chào bạn {{company_name}}" || o["x"] == nil || j["translated"].(float64) != 1 {
		t.Fatalf("lần 1: %v %v", o, j["translated"])
	}
	// 2) lưu lại không đổi: không dịch lại
	before := *calls
	j = put(`{"ov":{"Xin chào":` + mustJSON(o) + `}}`)
	if *calls != before || j["translated"].(float64) != 0 {
		t.Fatalf("không được dịch lại: %d -> %d", before, *calls)
	}
	// 3) đổi tiếng Việt: dịch lại vì EN là bản máy dịch
	o2 := map[string]any{"vi": "Tạm biệt", "en": o["en"], "x": o["x"]}
	j = put(`{"ov":{"Xin chào":` + mustJSON(o2) + `}}`)
	if ov(j, "Xin chào")["en"] != "EN: Tạm biệt" {
		t.Fatalf("lần 3: %v", ov(j, "Xin chào"))
	}
	// 4) người dùng tự sửa English: giữ nguyên, bỏ cờ tự dịch, đổi tiếng Việt cũng không ghi đè
	o3 := ov(j, "Xin chào")
	o3["en"] = "Goodbye (tay)"
	j = put(`{"ov":{"Xin chào":` + mustJSON(o3) + `}}`)
	o4 := ov(j, "Xin chào")
	if o4["en"] != "Goodbye (tay)" || o4["x"] != nil {
		t.Fatalf("lần 4: %v", o4)
	}
	o4["vi"] = "Hẹn gặp lại"
	j = put(`{"ov":{"Xin chào":` + mustJSON(o4) + `}}`)
	if ov(j, "Xin chào")["en"] != "Goodbye (tay)" {
		t.Fatalf("lần 5 ghi đè bản tự sửa: %v", ov(j, "Xin chào"))
	}
	// 6) hỏi đáp và báo giá cũng tự dịch
	j = put(`{"faq":[{"id":"a1","cat":{"vi":"Chung"},"q":{"vi":"Câu hỏi?"},"a":{"vi":"Trả lời."}}],"quote":{"plans":[{"id":"p1","name":{"vi":"Gói A"},"price":{"vi":"Liên hệ"},"features":[{"vi":"Tính năng một"}]}]}}`)
	c := j["content"].(map[string]any)
	faq := c["faq"].([]any)[0].(map[string]any)
	if faq["q"].(map[string]any)["en"] != "EN: Câu hỏi?" || faq["cat"].(map[string]any)["en"] != "EN: Chung" {
		t.Fatalf("faq: %v", faq)
	}
	pl := c["quote"].(map[string]any)["plans"].([]any)[0].(map[string]any)
	if pl["name"].(map[string]any)["en"] != "EN: Gói A" || pl["features"].([]any)[0].(map[string]any)["en"] != "EN: Tính năng một" {
		t.Fatalf("quote: %v", pl)
	}
	// 7b) khách hàng: mô tả tự dịch, logo phải là ảnh đã tải lên
	j = put(`{"clients":[{"id":"k1","name":"Công ty A","desc":{"vi":"Khách hàng thân thiết"}}]}`)
	cl := j["content"].(map[string]any)["clients"].([]any)[0].(map[string]any)
	if cl["desc"].(map[string]any)["en"] == "" || cl["name"] != "Công ty A" {
		t.Fatalf("clients: %v", cl)
	}
	if r := do(a, "PUT", cms, "/api/admin/content", []byte(`{"content":{"clients":[{"name":"X","logo":"http://evil/x.png"}]}}`), h); r.code != 400 {
		t.Fatalf("logo xấu phải 400, được %d", r.code)
	}
	// 7) dịch lỗi thì vẫn lưu được, EN để trống
	srv.Close()
	j = put(`{"ov":{"Lỗi":{"vi":"Chữ mới"}}}`)
	if ov(j, "Lỗi")["en"] != nil && ov(j, "Lỗi")["en"] != "" || j["translate_failed"].(float64) != 1 {
		t.Fatalf("lỗi dịch: %v", j)
	}
	// 8) báo giá không hợp lệ
	if r := do(a, "PUT", cms, "/api/admin/content", []byte(`{"content":{"quote":{"plans":[{"name":{"vi":""}}]}}}`), h); r.code != 400 {
		t.Fatalf("gói thiếu tên phải 400, được %d", r.code)
	}
	// công khai có quote
	pub := do(a, "GET", "example.vn", "/api/content", nil, nil).json(t)
	if _, ok := pub["clients"]; !ok {
		t.Fatal("thiếu clients ở /api/content")
	}
	if r := do(a, "GET", cms, "/", nil, nil); !strings.Contains(r.hdr.Get("Content-Security-Policy"), "img-src data: blob: 'self' https://example.vn") {
		t.Fatalf("CMS phải hiện được ảnh mẫu của website: %s", r.hdr.Get("Content-Security-Policy"))
	}
	if r := do(a, "GET", cms, "/", nil, nil); !strings.Contains(r.hdr.Get("Content-Security-Policy"), "frame-src 'self' https://example.vn") {
		t.Fatalf("CSP trang quản trị phải cho nhúng website chính: %s", r.hdr.Get("Content-Security-Policy"))
	}
	if _, ok := pub["quote"]; !ok {
		t.Fatal("thiếu quote ở /api/content")
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

// fakeSMTP là máy chủ SMTP tối thiểu (không mã hoá, không đăng nhập) để thử gửi thư.
func fakeSMTP(t *testing.T) (host string, port int, msgs chan string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	msgs = make(chan string, 4)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				rd := bufio.NewReader(c)
				c.Write([]byte("220 fake ESMTP\r\n"))
				var data strings.Builder
				in := false
				for {
					line, err := rd.ReadString('\n')
					if err != nil {
						return
					}
					if in {
						if line == ".\r\n" {
							in = false
							msgs <- data.String()
							c.Write([]byte("250 queued\r\n"))
						} else {
							data.WriteString(line)
						}
						continue
					}
					cmd := strings.ToUpper(strings.TrimSpace(line))
					switch {
					case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
						c.Write([]byte("250 fake\r\n"))
					case strings.HasPrefix(cmd, "DATA"):
						in = true
						c.Write([]byte("354 go\r\n"))
					case strings.HasPrefix(cmd, "QUIT"):
						c.Write([]byte("221 bye\r\n"))
						return
					default:
						c.Write([]byte("250 ok\r\n"))
					}
				}
			}(c)
		}
	}()
	h, p, _ := net.SplitHostPort(l.Addr().String())
	port, _ = strconv.Atoi(p)
	return h, port, msgs
}

func TestSMTPConfigAndSend(t *testing.T) {
	a := testApp(t)
	ck := login(t, a)
	h := map[string]string{"Cookie": ck, "X-CMS": "1"}
	// mặc định điền sẵn theo hộp thư iNET, chưa có mật khẩu
	g := do(a, "GET", cms, "/api/admin/smtp", nil, h).json(t)
	if g["has_password"] != false || g["smtp"].(map[string]any)["host"] != "mail.3rdhubvietnam.tech" || g["smtp"].(map[string]any)["port"].(float64) != 465 {
		t.Fatalf("mặc định: %v", g)
	}
	host, port, msgs := fakeSMTP(t)
	body := map[string]any{"host": host, "port": port, "security": "none", "user": "", "from_email": "hello@3rdhubvietnam.tech", "from_name": "3RDHub Vietnam", "notify_to": "ops@example.vn", "notify_leads": true, "password": "bi-mat-123"}
	r := do(a, "PUT", cms, "/api/admin/smtp", []byte(mustJSON(body)), h)
	if r.code != 200 || strings.Contains(string(r.body), "bi-mat-123") || r.json(t)["has_password"] != true {
		t.Fatalf("lưu smtp %d %s", r.code, r.body)
	}
	// mật khẩu không nằm ở đâu công khai, trong DB chỉ ở dạng mã hoá
	if pub := do(a, "GET", "example.vn", "/api/content", nil, nil); strings.Contains(string(pub.body), "bi-mat-123") || strings.Contains(string(pub.body), "pass_enc") {
		t.Fatal("rò mật khẩu ở /api/content")
	}
	var raw string
	a.pool.QueryRow(t.Context(), `SELECT value::text FROM kv WHERE key='smtp'`).Scan(&raw)
	if strings.Contains(raw, "bi-mat-123") || !strings.Contains(raw, "pass_enc") {
		t.Fatalf("mật khẩu phải được mã hoá: %s", raw)
	}
	if pw, err := a.unseal(a.loadSMTP(t.Context()).PassEnc); err != nil || pw != "bi-mat-123" {
		t.Fatalf("giải mã: %q %v", pw, err)
	}
	// lưu lại không gửi mật khẩu thì giữ mật khẩu cũ
	body2 := map[string]any{"host": host, "port": port, "security": "none", "user": "", "from_email": "hello@3rdhubvietnam.tech", "notify_to": "ops@example.vn", "notify_leads": true}
	if r := do(a, "PUT", cms, "/api/admin/smtp", []byte(mustJSON(body2)), h); r.json(t)["has_password"] != true {
		t.Fatal("mất mật khẩu khi lưu lại")
	}
	// gửi thử
	if r := do(a, "POST", cms, "/api/admin/smtp-test", []byte(`{"to":"a@b.vn"}`), h); r.code != 200 {
		t.Fatalf("gửi thử %d %s", r.code, r.body)
	}
	m := <-msgs
	if !strings.Contains(m, "To: a@b.vn") || !strings.Contains(m, "Subject: =?utf-8?q?") || !strings.Contains(m, "Content-Transfer-Encoding: base64") {
		t.Fatalf("thư sai: %s", m)
	}
	// bật thư xác nhận cho khách; yêu cầu mới → thư báo đội ngũ (HTML) + thư xác nhận cho khách
	body3 := map[string]any{"host": host, "port": port, "security": "none", "user": "", "from_email": "hello@3rdhubvietnam.tech", "notify_to": "ops@example.vn, sale@example.vn", "notify_leads": true, "confirm_customer": true}
	if r := do(a, "PUT", cms, "/api/admin/smtp", []byte(mustJSON(body3)), h); r.code != 200 {
		t.Fatalf("smtp 3: %d %s", r.code, r.body)
	}
	// Zalo Bot giả lập (ZNS đã gỡ: trang không tự làm mới token Zalo OA)
	var botHits []string
	var zmu sync.Mutex
	zsrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		zmu.Lock()
		defer zmu.Unlock()
		switch {
		case strings.Contains(r.URL.Path, "/sendMessage"):
			botHits = append(botHits, r.URL.Path+" "+string(b))
			w.Write([]byte(`{"ok":true,"result":{}}`))
		default:
			t.Errorf("không được gọi %s", r.URL.Path)
		}
	}))
	defer zsrv.Close()
	zaloBotURL = zsrv.URL
	zb := map[string]any{"bot_on": true, "bot_token": "123:abc", "bot_chats": "chat-1, chat-2"}
	zr := do(a, "PUT", cms, "/api/admin/zalo", []byte(mustJSON(zb)), h)
	if zr.code != 200 || strings.Contains(string(zr.body), "123:abc") || zr.json(t)["has_bot_token"] != true {
		t.Fatalf("lưu zalo %d %s", zr.code, zr.body)
	}
	lead := `{"name":"Nguyễn Văn A","phone":"0901234567","email":"khach@example.vn","company":"Cty","need":"Báo giá","message":"Cần báo giá hệ thống"}`
	if r := do(a, "POST", "example.vn", "/api/lead", []byte(lead), nil); r.code != 200 {
		t.Fatalf("lead %d", r.code)
	}
	m1, m2 := <-msgs, <-msgs
	if !strings.Contains(m1, "To: ops@example.vn, sale@example.vn") || !strings.Contains(m1, "multipart/alternative") || !strings.Contains(m1, "text/html") || !strings.Contains(m1, "Reply-To: khach@example.vn") {
		t.Fatalf("thư báo đội ngũ: %s", m1)
	}
	if !strings.Contains(m2, "To: khach@example.vn") || !strings.Contains(m2, "text/html") {
		t.Fatalf("thư xác nhận khách: %s", m2)
	}
	for i := 0; i < 50; i++ {
		zmu.Lock()
		n := len(botHits)
		zmu.Unlock()
		if n >= 2 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	zmu.Lock()
	if len(botHits) != 2 || !strings.Contains(botHits[0], "/bot123:abc/sendMessage") || !strings.Contains(botHits[0], "Nguyễn Văn A") {
		t.Fatalf("zalo bot: %v", botHits)
	}
	zmu.Unlock()
	lg := do(a, "GET", cms, "/api/admin/notify-log", nil, h)
	if !strings.Contains(string(lg.body), "Zalo Bot") || !strings.Contains(string(lg.body), "Email khách") {
		t.Fatalf("nhật ký: %s", lg.body)
	}
	if pv := do(a, "GET", cms, "/api/admin/email-preview?kind=customer", nil, h); pv.code != 200 || !strings.Contains(string(pv.body), "Cảm ơn") {
		t.Fatalf("xem trước thư: %d", pv.code)
	}
	// dữ liệu xấu
	for name, bd := range map[string]map[string]any{
		"host xấu":  {"host": "a b", "port": 465, "security": "ssl", "from_email": "x@y.vn"},
		"cổng xấu":  {"host": "mail.x.vn", "port": 0, "security": "ssl", "from_email": "x@y.vn"},
		"kiểu xấu":  {"host": "mail.x.vn", "port": 465, "security": "ftp", "from_email": "x@y.vn"},
		"email xấu": {"host": "mail.x.vn", "port": 465, "security": "ssl", "from_email": "x\r\nBcc: z@z.vn"},
	} {
		if r := do(a, "PUT", cms, "/api/admin/smtp", []byte(mustJSON(bd)), h); r.code != 400 {
			t.Errorf("%s: mong 400, được %d", name, r.code)
		}
	}
	if r := do(a, "GET", "example.vn", "/api/admin/smtp", nil, nil); r.code != 404 {
		t.Errorf("smtp không được lộ ở tên miền chính: %d", r.code)
	}
	_ = url.Values{}
}

func TestAdminTranslateEndpoint(t *testing.T) {
	a := testApp(t)
	srv, _ := fakeTranslate(t)
	a.tr = &translator{client: srv.Client(), url: srv.URL}
	h := map[string]string{"Cookie": login(t, a), "X-CMS": "1"}
	r := do(a, "POST", cms, "/api/admin/translate", []byte(`{"texts":["Xin chào","","Tạm biệt"]}`), h)
	if r.code != 200 {
		t.Fatalf("%d %s", r.code, r.body)
	}
	got := r.json(t)["texts"].([]any)
	if len(got) != 3 || got[0] != "EN: Xin chào" || got[1] != "" || got[2] != "EN: Tạm biệt" {
		t.Fatalf("dịch tức thì: %v", got)
	}
	if r := do(a, "POST", cms, "/api/admin/translate", []byte(`{"texts":[]}`), h); r.code != 400 {
		t.Fatalf("rỗng phải 400, được %d", r.code)
	}
	if r := do(a, "POST", cms, "/api/admin/translate", []byte(`{"texts":["a"]}`), map[string]string{}); r.code != 401 {
		t.Fatalf("chưa đăng nhập phải 401, được %d", r.code)
	}
}

// Sửa tiếng Việt mà English vẫn là bản mặc định cũ (vd. giá "35tr" -> "Liên hệ", English còn "35M VND"): hệ thống phải tự dịch lại.
func TestTranslateStaleEnglish(t *testing.T) {
	a := testApp(t)
	srv, _ := fakeTranslate(t)
	a.tr = &translator{client: srv.Client(), url: srv.URL}
	c, _, err := a.currentContent(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var idx = -1
	for i, p := range c.Quote.Plans {
		if p.ID == "mua-source" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("thiếu gói mua-source")
	}
	c.Quote.Plans[idx].Price = Pair{VI: "Liên hệ", EN: "35M VND"}
	done, _ := a.autoTranslate(context.Background(), &c, c)
	if got := c.Quote.Plans[idx].Price.EN; done == 0 || got != "EN: Liên hệ" {
		t.Fatalf("English phải dịch lại theo tiếng Việt mới: %q (done=%d)", got, done)
	}
	// còn khớp mặc định thì không dịch thêm
	c2, _, _ := a.currentContent(context.Background())
	if d, _ := a.autoTranslate(context.Background(), &c2, c2); d != 0 {
		t.Fatalf("nội dung mặc định không được dịch lại: %d", d)
	}
}

func TestEnsureNewProjects(t *testing.T) {
	a := testApp(t)
	ctx := context.Background()
	c, _, _ := a.currentContent(ctx)
	if len(c.Product.Projects) == 0 { // bản đã lưu theo mặc định cũ (4 dự án, chưa có 3Credit)
		def, _ := loadDefaults()
		c.Product.Projects = def.Product.Projects[:4]
	}
	has := func(c Content) bool {
		for _, p := range c.Product.Projects {
			if p.ID == "3credit" {
				return true
			}
		}
		return false
	}
	var keep []Project
	for _, p := range c.Product.Projects {
		if p.ID != "3credit" {
			keep = append(keep, p)
		}
	}
	c.Product.Projects = keep
	if err := a.saveContent(ctx, c, "thử"); err != nil {
		t.Fatal(err)
	}
	a.pool.Exec(ctx, `DELETE FROM kv WHERE key='mig_project_3credit'`)
	a.ensureNewProjects(ctx)
	c2, _, _ := a.currentContent(ctx)
	if !has(c2) {
		t.Fatal("phải tự thêm 3Credit")
	}
	var pj Project
	for _, p := range c2.Product.Projects {
		if p.ID == "3credit" {
			pj = p
		}
	}
	if pj.Logo != "/img/3credit-powered.webp" || pj.Link != "https://3credit.asia" {
		t.Fatalf("thiếu logo, liên kết hoặc đơn vị sở hữu: %+v", pj)
	}
	// xoá đi thì không tự hiện lại
	c2.Product.Projects = keep
	a.saveContent(ctx, c2, "xoá")
	a.ensureNewProjects(ctx)
	if c3, _, _ := a.currentContent(ctx); has(c3) {
		t.Fatal("đã xoá thì không được tự thêm lại")
	}
	// kiểm tra đầu vào: ảnh ngoài hay địa chỉ không https bị từ chối
	if _, err := cleanAssetPath("https://evil.example/x.png", "Logo"); err == nil {
		t.Fatal("ảnh ngoài phải bị từ chối")
	}
	if _, err := cleanHTTPS("javascript:alert(1)", "Web"); err == nil {
		t.Fatal("địa chỉ không https phải bị từ chối")
	}
}

// Tab Tuyển dụng: lưu qua CMS, tự dịch sang English, công khai qua /api/content.
func TestJobs(t *testing.T) {
	a := testApp(t)
	srv, _ := fakeTranslate(t)
	a.tr = &translator{client: srv.Client(), url: srv.URL}
	ck := login(t, a)
	h := map[string]string{"Cookie": ck, "X-CMS": "1"}
	r := do(a, "PUT", cms, "/api/admin/content", []byte(`{"content":{"jobs":[{"id":"j1","title":{"vi":"Lập trình viên Go"},"dept":{"vi":"Kỹ thuật"},"open":true}]}}`), h)
	if r.code != 200 {
		t.Fatalf("lưu %d %s", r.code, r.body)
	}
	g := do(a, "GET", cms, "/api/content", nil, nil)
	jobs, _ := g.json(t)["jobs"].([]any)
	if len(jobs) != 1 {
		t.Fatalf("jobs = %v", g.body)
	}
	j := jobs[0].(map[string]any)
	if j["title"].(map[string]any)["en"] != "EN: Lập trình viên Go" || j["open"] != true {
		t.Fatalf("job = %v", j)
	}
	r = do(a, "PUT", cms, "/api/admin/content", []byte(`{"content":{"jobs":[{"id":"j1","title":{"vi":" "}}]}}`), h)
	if r.code != 400 {
		t.Fatalf("thiếu tên vị trí phải bị từ chối, được %d", r.code)
	}
}

// Có sẵn vị trí tuyển dụng mẫu, mặc định ẩn khỏi website.
func TestSampleJobs(t *testing.T) {
	a := testApp(t)
	ctx := context.Background()
	a.ensureSampleJobs(ctx)
	c, _, err := a.currentContent(ctx)
	if err != nil || len(c.Jobs) != 3 {
		t.Fatalf("jobs = %d, %v", len(c.Jobs), err)
	}
	for _, j := range c.Jobs {
		if j.Open || j.Title.VI == "" || j.Title.EN == "" || j.Reqs.EN == "" {
			t.Fatalf("vị trí mẫu phải ẩn và đủ hai ngôn ngữ: %+v", j)
		}
	}
}

// Hồ sơ ứng tuyển đi qua /api/lead, thư báo dùng lời lẽ tuyển dụng.
func TestJobApplicationMail(t *testing.T) {
	l := leadRow{ID: 7, TS: 1, Name: "Lan", Phone: "0901234567", Email: "lan@example.com", Need: jobNeedPrefix + "Lập trình viên", Message: "CV: https://x.example/cv", Lang: "vi"}
	b := brand{Site: "https://example.com", Company: "Cty", Hotline: "1", Email: "a@b.c"}
	sub, txt, html := customerMail(b, l)
	if !strings.Contains(sub, "hồ sơ ứng tuyển") || !strings.Contains(txt, "Lập trình viên") || strings.Contains(html, "báo giá") {
		t.Fatalf("thư khách: %q %q", sub, txt)
	}
	sub, _, _ = staffMail(b, l, "https://cms.example.com")
	if !strings.Contains(sub, "Hồ sơ ứng tuyển #7") || !strings.Contains(sub, "Lập trình viên") {
		t.Fatalf("thư đội ngũ: %q", sub)
	}
	l.Need = "Báo giá"
	if sub, _, _ = staffMail(b, l, "x"); !strings.Contains(sub, "Yêu cầu mới") {
		t.Fatalf("yêu cầu thường bị đổi: %q", sub)
	}
}

// "Lưu, không dịch": translate=false giữ nguyên English đang có (kể cả trống); banner chỉ nhận ảnh của website.
func TestSaveWithoutTranslate(t *testing.T) {
	a := testApp(t)
	srv, calls := fakeTranslate(t)
	a.tr = &translator{client: srv.Client(), url: srv.URL}
	ck := login(t, a)
	h := map[string]string{"Cookie": ck, "X-CMS": "1"}
	r := do(a, "PUT", cms, "/api/admin/content", []byte(`{"translate":false,"content":{"jobs":[{"id":"j1","title":{"vi":"Kế toán"},"banner":"/uploads/a.webp","desc":{"vi":"**Đậm**\n\n![x](/uploads/a.webp)"},"open":true}]}}`), h)
	if r.code != 200 || *calls != 0 {
		t.Fatalf("lưu không dịch: %d %s, gọi dịch %d lần", r.code, r.body, *calls)
	}
	j := r.json(t)["content"].(map[string]any)["jobs"].([]any)[0].(map[string]any)
	if j["title"].(map[string]any)["en"] != "" || j["banner"] != "/uploads/a.webp" {
		t.Fatalf("job = %v", j)
	}
	r = do(a, "PUT", cms, "/api/admin/content", []byte(`{"content":{"jobs":[{"id":"j1","title":{"vi":"Kế toán"},"banner":"https://evil.example/x.png"}]}}`), h)
	if r.code != 400 {
		t.Fatalf("banner ngoài phải bị từ chối, được %d", r.code)
	}
}

func TestJobBanners(t *testing.T) {
	a := testApp(t)
	ctx := context.Background()
	a.ensureSampleJobs(ctx)
	c, _, _ := a.currentContent(ctx)
	for i := range c.Jobs {
		if c.Jobs[i].Banner == "" {
			t.Fatalf("vị trí mẫu %s thiếu banner", c.Jobs[i].ID)
		}
		c.Jobs[i].Banner = ""
	}
	if err := a.saveContent(ctx, c, "thử"); err != nil {
		t.Fatal(err)
	}
	a.pool.Exec(ctx, `DELETE FROM kv WHERE key='mig_job_banners'`)
	a.ensureJobBanners(ctx)
	c2, _, _ := a.currentContent(ctx)
	for _, j := range c2.Jobs {
		if j.Banner == "" {
			t.Fatalf("chưa gắn banner cho %s", j.ID)
		}
	}
}

// Vị trí tuyển dụng: địa chỉ bài tự tạo (không dấu, không trùng), ngày hợp lệ, hạn sau ngày đăng.
func TestJobFields(t *testing.T) {
	a := testApp(t)
	ck := login(t, a)
	h := map[string]string{"Cookie": ck, "X-CMS": "1"}
	put := func(jobs string) (int, map[string]any) {
		r := do(a, "PUT", cms, "/api/admin/content", []byte(`{"translate":false,"content":{"jobs":`+jobs+`}}`), h)
		if r.code != 200 {
			return r.code, nil
		}
		return r.code, r.json(t)
	}
	code, j := put(`[{"id":"a","title":{"vi":"Lập trình viên Đồ họa"},"posted":"2026-11-30","deadline":"2026-12-31","count":" 02 ","open":true},{"id":"b","title":{"vi":"Lập trình viên Đồ họa"},"open":true}]`)
	if code != 200 {
		t.Fatalf("lưu %d", code)
	}
	jobs := j["content"].(map[string]any)["jobs"].([]any)
	s0, s1 := jobs[0].(map[string]any), jobs[1].(map[string]any)
	if s0["slug"] != "lap-trinh-vien-do-hoa" || s1["slug"] != "lap-trinh-vien-do-hoa-2" || s0["count"] != "02" {
		t.Fatalf("slug/count: %v %v", s0, s1)
	}
	for _, bad := range []string{
		`[{"id":"a","title":{"vi":"X"},"posted":"30/11/2026"}]`,
		`[{"id":"a","title":{"vi":"X"},"posted":"2026-12-10","deadline":"2026-12-01"}]`,
		`[{"id":"a","title":{"vi":"X"},"deadline":"2026-02-31"}]`,
	} {
		if code, _ := put(bad); code != 400 {
			t.Fatalf("phải từ chối %s, được %d", bad, code)
		}
	}
}
