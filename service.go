package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type FileInfo struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
}

type OpResult struct {
	Saved        int      `json:"saved"`
	Skipped      int      `json:"skipped"`
	Total        int      `json:"total"`
	Pages        int      `json:"pages"`
	Processed    int      `json:"processed"`
	Created      int      `json:"created"`
	Updated      int      `json:"updated"`
	Errors       int      `json:"errors"`
	SkippedExist int      `json:"skipped_exist"`
	Batches      int      `json:"batches"`
	Error        string   `json:"error,omitempty"`
	Details      []string `json:"details,omitempty"`
}

type SyncItem struct {
	Module string   `json:"module"`
	Result OpResult `json:"result"`
}

type Service struct {
	mu      sync.Mutex
	dataDir string
	cfg     *Config
}

func NewService(dataDir string) (*Service, error) {
	cfg, err := loadConfig(dataDir)
	if err != nil {
		return nil, err
	}
	return &Service{dataDir: dataDir, cfg: cfg}, nil
}

func (s *Service) State() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]any{
		"active_site": s.cfg.ActiveSite,
		"sites":       s.cfg.Sites,
		"data_dir":    s.dataDir,
		"modules":     Modules,
	}
}

func (s *Service) AddSite(domain string) error {
	domain = normalizeDomain(domain)
	if domain == "" {
		return errors.New("invalid domain")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.ensure(domain)
	if s.cfg.ActiveSite == "" {
		s.cfg.ActiveSite = domain
	}
	return s.cfg.save(s.dataDir)
}

func (s *Service) DeleteSite(domain string) error {
	domain = normalizeDomain(domain)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.cfg.Sites[:0]
	for _, st := range s.cfg.Sites {
		if st.Domain != domain {
			out = append(out, st)
		}
	}
	s.cfg.Sites = out
	if s.cfg.ActiveSite == domain {
		s.cfg.ActiveSite = ""
		if len(s.cfg.Sites) > 0 {
			s.cfg.ActiveSite = s.cfg.Sites[0].Domain
		}
	}
	return s.cfg.save(s.dataDir)
}

func (s *Service) SetActiveSite(domain string) error {
	domain = normalizeDomain(domain)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cfg.find(domain) == nil {
		return errors.New("site not found")
	}
	s.cfg.ActiveSite = domain
	return s.cfg.save(s.dataDir)
}

func (s *Service) SetKey(domain, module, key string) error {
	domain = normalizeDomain(domain)
	if moduleByKey(module) == nil {
		return errors.New("unknown module")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.cfg.ensure(domain)
	if st.Keys == nil {
		st.Keys = map[string]string{}
	}
	st.Keys[module] = strings.TrimSpace(key)
	return s.cfg.save(s.dataDir)
}

func (s *Service) siteKey(domain, module string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.cfg.find(normalizeDomain(domain))
	if st == nil {
		return ""
	}
	return strings.TrimSpace(st.Keys[module])
}

func (s *Service) siteDir(domain string) string {
	return filepath.Join(s.dataDir, normalizeDomain(domain))
}

func (s *Service) moduleDir(domain string, def *ModuleDef) string {
	return filepath.Join(s.siteDir(domain), def.Subdir)
}

func safePart(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	var b strings.Builder
	prevDash := false
	for _, r := range v {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.'
		if ok {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-.")
}

func (s *Service) ListFiles(domain, module string) ([]FileInfo, error) {
	def := moduleByKey(module)
	if def == nil {
		return nil, errors.New("unknown module")
	}
	dir := s.moduleDir(domain, def)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []FileInfo{}, nil
		}
		return nil, err
	}
	out := []FileInfo{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if def.IsCSS {
			if name != "style.css" {
				continue
			}
		} else if !strings.HasSuffix(strings.ToLower(name), ".html") {
			continue
		}
		info, _ := e.Info()
		if info != nil {
			out = append(out, FileInfo{Name: name, Size: info.Size(), Modified: info.ModTime().Format("2006-01-02 15:04:05")})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *Service) filePath(domain, module, file string) (string, error) {
	def := moduleByKey(module)
	if def == nil {
		return "", errors.New("unknown module")
	}
	base := filepath.Base(file)
	if base != file || base == "." || base == "" || strings.Contains(base, "..") {
		return "", errors.New("invalid file name")
	}
	if def.IsCSS && base != "style.css" {
		return "", errors.New("only style.css is allowed")
	}
	if !def.IsCSS && !strings.HasSuffix(strings.ToLower(base), ".html") {
		return "", errors.New("only .html files are allowed")
	}
	return filepath.Join(s.moduleDir(domain, def), base), nil
}

func (s *Service) ReadFile(domain, module, file string) (string, error) {
	p, err := s.filePath(domain, module, file)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *Service) SaveFile(domain, module, file, content string) error {
	p, err := s.filePath(domain, module, file)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(content), 0o644)
}

func (s *Service) Download(ctx context.Context, domain, module string, options map[string]string) (OpResult, error) {
	def := moduleByKey(module)
	if def == nil {
		return OpResult{}, errors.New("unknown module")
	}
	key := s.siteKey(domain, module)
	if key == "" {
		return OpResult{}, errors.New("API key is not set for this section")
	}
	client := NewCommerceClient(domain, key)
	if def.IsCSS {
		css, err := client.DownloadCSS(ctx)
		if err != nil {
			return OpResult{Error: err.Error()}, nil
		}
		p := filepath.Join(s.siteDir(domain), "style.css")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return OpResult{Error: err.Error()}, nil
		}
		if err := os.WriteFile(p, []byte(css), 0o644); err != nil {
			return OpResult{Error: err.Error()}, nil
		}
		return OpResult{Saved: 1, Total: 1, Pages: 1}, nil
	}

	perPage := 2000
	if v := strings.TrimSpace(options["per_page"]); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > 2000 {
				n = 2000
			}
			perPage = n
		}
	}
	baseQuery := url.Values{}
	for k, v := range options {
		if k == "per_page" || k == "page" || strings.TrimSpace(v) == "" {
			continue
		}
		baseQuery.Set(k, strings.TrimSpace(v))
	}
	res := OpResult{}
	dir := s.moduleDir(domain, def)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, err
	}
	totalPages := 1
	for page := 1; page <= totalPages && page <= 1000; page++ {
		q := url.Values{}
		for k, v := range baseQuery {
			q[k] = v
		}
		q.Set("per_page", strconv.Itoa(perPage))
		q.Set("page", strconv.Itoa(page))
		items, total, pages, err := client.GetList(ctx, def.APIPath, def.ListKeyOrDefault(), q)
		if err != nil {
			res.Error = err.Error()
			break
		}
		if pages < 1 {
			pages = 1
		}
		if pages == 1 && len(items) >= perPage && total > len(items) {
			pages = int(math.Ceil(float64(total) / float64(perPage)))
		}
		totalPages = pages
		res.Total = total
		res.Pages = page
		for _, item := range items {
			name, err := s.saveItem(dir, def, item)
			if err != nil {
				res.Skipped++
				res.Details = append(res.Details, err.Error())
				continue
			}
			_ = name
			res.Saved++
		}
		if len(items) == 0 {
			break
		}
	}
	return res, nil
}

func (m ModuleDef) ListKeyOrDefault() string {
	if m.EnvelopeKey != "" {
		return m.EnvelopeKey
	}
	return m.Key
}

func (s *Service) saveItem(dir string, def *ModuleDef, item map[string]any) (string, error) {
	meta := map[string]string{}
	for _, f := range def.Fields {
		if v, ok := item[f.Name]; ok && v != nil {
			meta[f.Name] = metaValue(v)
		}
	}
	id := meta["id"]
	if id == "" {
		if v, ok := item["id"]; ok {
			id = metaValue(v)
			meta["id"] = id
		}
	}
	content := ""
	if def.ContentField != "" {
		if v, ok := item[def.ContentField]; ok && v != nil {
			if str, ok := v.(string); ok {
				content = str
			} else {
				content = metaValue(v)
			}
		}
	}
	filename := buildFilename(def, meta, id)
	abs := filepath.Join(dir, filename)
	order := make([]string, 0, len(def.Fields))
	for _, f := range def.Fields {
		order = append(order, f.Name)
	}
	if err := os.WriteFile(abs, []byte(buildRecordHTML(Record{Meta: meta, Content: content}, order)), 0o644); err != nil {
		return "", err
	}
	return filename, nil
}

func buildFilename(def *ModuleDef, meta map[string]string, id string) string {
	slug := meta["slug"]
	if slug == "" {
		if def.Key == "blog_categories" || def.Key == "shop_categories" {
			slug = meta["category_name"]
		} else if def.Key == "shop_producers" {
			slug = meta["producer_name"]
		} else if def.Key == "shop_collections" {
			slug = meta["collection_name"]
		}
	}
	if slug == "" {
		slug = meta["name"]
	}
	if slug == "" {
		slug = meta["title"]
	}
	if slug == "" {
		slug = "item"
	}
	lang := meta["language"]
	if lang == "" {
		if v := meta["category_lang"]; v != "" {
			lang = v
		} else if v := meta["producer_lang"]; v != "" {
			lang = v
		} else if v := meta["collection_lang"]; v != "" {
			lang = v
		}
	}
	if id == "" || id == "0" {
		id = "new"
	}
	sp := safePart(slug)
	if sp == "" {
		sp = "item"
	}
	if sp == "item" && slug != "item" {
		sp = safePart(fmt.Sprintf("item-%d", time.Now().UnixNano()))
	}
	if len(sp) > 70 {
		sp = sp[:70]
	}
	if lang == "" {
		lang = "ru"
	}
	return id + "-" + sp + "-" + safePart(lang) + ".html"
}

func (s *Service) Upload(ctx context.Context, domain, module string, files []string, mode string, dryRun bool) (OpResult, error) {
	def := moduleByKey(module)
	if def == nil {
		return OpResult{}, errors.New("unknown module")
	}
	key := s.siteKey(domain, module)
	if key == "" {
		return OpResult{}, errors.New("API key is not set for this section")
	}
	client := NewCommerceClient(domain, key)
	if mode != "insert" && mode != "update" {
		mode = "all"
	}
	if def.IsCSS {
		p := filepath.Join(s.siteDir(domain), "style.css")
		b, err := os.ReadFile(p)
		if err != nil {
			return OpResult{Error: "style.css not found. Download CSS first."}, nil
		}
		if strings.TrimSpace(string(b)) == "" {
			return OpResult{Error: "style.css is empty"}, nil
		}
		res := OpResult{Processed: 1, Total: 1}
		if dryRun {
			return res, nil
		}
		if err := client.UploadCSS(ctx, string(b)); err != nil {
			res.Errors = 1
			res.Error = err.Error()
			return res, nil
		}
		res.Updated = 1
		res.Batches = 1
		return res, nil
	}

	if len(files) == 0 {
		list, err := s.ListFiles(domain, module)
		if err != nil {
			return OpResult{}, err
		}
		for _, f := range list {
			files = append(files, f.Name)
		}
	}
	res := OpResult{}
	var payloads []map[string]any
	order := make([]string, 0, len(def.Fields))
	for _, f := range def.Fields {
		order = append(order, f.Name)
	}
	for _, file := range files {
		p, err := s.filePath(domain, module, file)
		if err != nil {
			res.Skipped++
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			res.Skipped++
			res.Details = append(res.Details, file+": "+err.Error())
			continue
		}
		rec := parseRecordHTML(string(b))
		payload := map[string]any{}
		hasDelete := strings.EqualFold(rec.Meta["delete"], "true") || rec.Meta["delete"] == "1"
		for _, f := range def.Fields {
			raw, ok := rec.Meta[f.Name]
			if !ok {
				continue
			}
			if f.Name == "delete" {
				continue
			}
			if strings.TrimSpace(raw) == "" {
				if f.Type == "string" || f.Type == "list" || f.Type == "json" {
					continue
				}
			}
			if f.Name == "id" {
				if n, _ := strconv.Atoi(strings.TrimSpace(raw)); n <= 0 {
					continue
				}
			}
			payload[f.Name] = coerceField(f, raw)
		}
		if def.ContentField != "" && strings.TrimSpace(rec.Content) != "" {
			payload[def.ContentField] = rec.Content
		}
		if hasDelete {
			payload["delete"] = true
			if id, ok := rec.Meta["id"]; ok && strings.TrimSpace(id) != "" {
				payload["id"] = coerceField(Field{Name: "id", Type: "int"}, id)
			}
		}
		id, _ := payload["id"].(int)
		if mode != "insert" && id > 0 {
			payload["update_exists"] = true
		}
		payloads = append(payloads, payload)
		res.Processed++
	}
	res.Total = res.Processed
	if dryRun || len(payloads) == 0 {
		return res, nil
	}

	const batchSize = 200
	method := http.MethodPost
	if mode == "update" {
		method = http.MethodPut
	}
	for i := 0; i < len(payloads); i += batchSize {
		end := i + batchSize
		if end > len(payloads) {
			end = len(payloads)
		}
		chunk := payloads[i:end]
		res.Batches++
		data, err := client.SendBatch(ctx, method, def.APIPath, def.EnvelopeKey, chunk)
		if err != nil {
			res.Errors += len(chunk)
			res.Error = err.Error()
			res.Details = append(res.Details, err.Error())
			continue
		}
		results := listFromResponse(data, def.ListKeyOrDefault())
		if len(results) == 0 {
			results = make([]map[string]any, len(chunk))
		}
		for idx, r := range results {
			hasErr := false
			for _, k := range []string{"errors_global", "errors"} {
				if v, ok := r[k]; ok && v != nil {
					switch vv := v.(type) {
					case []any:
						hasErr = hasErr || len(vv) > 0
					case string:
						hasErr = hasErr || vv != ""
					}
				}
			}
			if hasErr {
				res.Errors++
				res.Details = append(res.Details, fmt.Sprintf("#%d: %v", i+idx+1, r["errors_global"]))
				continue
			}
			if _, ok := r["added"]; ok {
				res.Created++
			} else {
				res.Updated++
			}
		}
		if len(results) < len(chunk) && len(results) > 0 {
			res.Updated += len(chunk) - len(results)
		}
	}
	return res, nil
}

func (s *Service) SyncDownload(ctx context.Context, domain string, moduleKeys []string) ([]SyncItem, error) {
	if len(moduleKeys) == 0 {
		for _, m := range Modules {
			moduleKeys = append(moduleKeys, m.Key)
		}
	}
	out := []SyncItem{}
	for _, key := range moduleKeys {
		if moduleByKey(key) == nil {
			continue
		}
		res, err := s.Download(ctx, domain, key, map[string]string{})
		if err != nil {
			res.Error = err.Error()
		}
		out = append(out, SyncItem{Module: key, Result: res})
	}
	return out, nil
}

func (s *Service) SyncUpload(ctx context.Context, domain string, moduleKeys []string, mode string, dryRun bool) ([]SyncItem, error) {
	if len(moduleKeys) == 0 {
		for _, m := range Modules {
			moduleKeys = append(moduleKeys, m.Key)
		}
	}
	out := []SyncItem{}
	for _, key := range moduleKeys {
		if moduleByKey(key) == nil {
			continue
		}
		res, err := s.Upload(ctx, domain, key, nil, mode, dryRun)
		if err != nil {
			res.Error = err.Error()
		}
		out = append(out, SyncItem{Module: key, Result: res})
	}
	return out, nil
}

var _ = json.Marshal
var _ fs.FileInfo
