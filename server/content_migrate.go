package main

import (
	"context"
	"log"
)

// ensureNewProjects thêm vào nội dung đang chạy những dự án mặc định mới (vd. 3Credit) mà bản đã lưu trong CMS chưa có.
// Mỗi dự án chỉ thêm đúng một lần (đánh dấu trong kv), nên nếu sau đó bạn xoá nó trong CMS thì sẽ không tự hiện lại.
func (a *App) ensureNewProjects(ctx context.Context) {
	def, err := loadDefaults()
	if err != nil {
		return
	}
	c, _, err := a.currentContent(ctx)
	if err != nil || len(c.Product.Projects) == 0 { // chưa có dự án nào lưu: giao diện dùng mặc định, đã có sẵn dự án mới
		return
	}
	var added []string
	for _, id := range []string{"3credit"} {
		var done bool
		if ok, _ := kvGet(ctx, a.pool, "mig_project_"+id, &done); ok && done {
			continue
		}
		has := false
		for _, p := range c.Product.Projects {
			if p.ID == id {
				has = true
			}
		}
		if !has {
			for _, p := range def.Product.Projects {
				if p.ID == id {
					c.Product.Projects = append(c.Product.Projects, p)
					added = append(added, p.Name.VI)
				}
			}
		}
		_ = kvSetPool(ctx, a.pool, "mig_project_"+id, true)
	}
	// logo 3Credit đổi sang bản có dòng "Powered by 3RDVN": cập nhật một lần cho dự án đã thêm trước đó
	var logoDone bool
	if ok, _ := kvGet(ctx, a.pool, "mig_3credit_logo_v2", &logoDone); !ok || !logoDone {
		for i := range c.Product.Projects {
			if p := &c.Product.Projects[i]; p.ID == "3credit" && p.Logo == "/img/3credit-icon.svg" {
				p.Logo = "/img/3credit-powered.webp"
				added = append(added, p.Name.VI+" (logo)")
			}
		}
		_ = kvSetPool(ctx, a.pool, "mig_3credit_logo_v2", true)
	}
	if len(added) == 0 {
		return
	}
	if err := a.saveContent(ctx, c, "Thêm dự án mới vào trang Sản phẩm: "+added[0]); err != nil {
		log.Printf("thêm dự án mới: %v", err)
	}
}

// ensureSampleJobs thêm một lần vài vị trí tuyển dụng mẫu (đang ẩn) vào nội dung đã lưu, để CMS có sẵn khuôn để sửa.
// Muốn hiện trên website: mở tab Tuyển dụng, sửa nội dung rồi bật "Đang tuyển". Xoá hết thì không tự thêm lại.
func (a *App) ensureSampleJobs(ctx context.Context) {
	var done bool
	if ok, _ := kvGet(ctx, a.pool, "mig_jobs_sample", &done); ok && done {
		return
	}
	def, err := loadDefaults()
	if err != nil {
		return
	}
	c, _, err := a.currentContent(ctx)
	if err != nil {
		return
	}
	if len(c.Jobs) == 0 && len(def.Jobs) > 0 {
		c.Jobs = def.Jobs
		if err := a.saveContent(ctx, c, "Thêm vị trí tuyển dụng mẫu (đang ẩn)"); err != nil {
			log.Printf("thêm vị trí mẫu: %v", err)
			return
		}
	}
	_ = kvSetPool(ctx, a.pool, "mig_jobs_sample", true)
}

// ensureJobBanners gắn ảnh banner mẫu một lần cho các vị trí mẫu đã lưu trước đó mà chưa có banner.
func (a *App) ensureJobBanners(ctx context.Context) {
	var done bool
	if ok, _ := kvGet(ctx, a.pool, "mig_job_banners", &done); ok && done {
		return
	}
	def, err := loadDefaults()
	if err != nil {
		return
	}
	c, _, err := a.currentContent(ctx)
	if err != nil {
		return
	}
	n := 0
	for i := range c.Jobs {
		if c.Jobs[i].Banner != "" {
			continue
		}
		for _, d := range def.Jobs {
			if d.ID == c.Jobs[i].ID && d.Banner != "" {
				c.Jobs[i].Banner = d.Banner
				n++
			}
		}
	}
	if n > 0 {
		if err := a.saveContent(ctx, c, "Thêm ảnh banner cho vị trí tuyển dụng mẫu"); err != nil {
			log.Printf("thêm banner mẫu: %v", err)
			return
		}
	}
	_ = kvSetPool(ctx, a.pool, "mig_job_banners", true)
}

// ensureJobFields điền ngày đăng, số lượng, địa chỉ cho các vị trí mẫu đã lưu trước khi có các trường này (một lần).
func (a *App) ensureJobFields(ctx context.Context) {
	var done bool
	if ok, _ := kvGet(ctx, a.pool, "mig_job_fields", &done); ok && done {
		return
	}
	def, err := loadDefaults()
	if err != nil {
		return
	}
	c, _, err := a.currentContent(ctx)
	if err != nil {
		return
	}
	n := 0
	for i := range c.Jobs {
		j := &c.Jobs[i]
		for _, d := range def.Jobs {
			if d.ID != j.ID {
				continue
			}
			if j.Slug == "" {
				j.Slug, n = d.Slug, n+1
			}
			if j.Posted == "" {
				j.Posted = d.Posted
			}
			if j.Count == "" {
				j.Count = d.Count
			}
		}
	}
	if n > 0 {
		if err := a.saveContent(ctx, c, "Bổ sung ngày đăng, số lượng cho vị trí tuyển dụng mẫu"); err != nil {
			log.Printf("bổ sung vị trí mẫu: %v", err)
			return
		}
	}
	_ = kvSetPool(ctx, a.pool, "mig_job_fields", true)
}
