package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed web/*
var webFS embed.FS

type Server struct {
	svc *Service
	web fs.FS
}

func NewServer(svc *Service, _ string) *Server {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	return &Server{svc: svc, web: sub}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func apiOK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "data": data})
}

func apiErr(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
}

func decodeBody(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			apiErr(w, &methodError{r.Method})
			return
		}
		apiOK(w, s.svc.State())
	})

	mux.HandleFunc("/api/sites/add", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain string `json:"domain"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		if err := s.svc.AddSite(req.Domain); err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, s.svc.State())
	})

	mux.HandleFunc("/api/sites/delete", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain string `json:"domain"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		if err := s.svc.DeleteSite(req.Domain); err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, s.svc.State())
	})

	mux.HandleFunc("/api/sites/active", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Domain string `json:"domain"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		if err := s.svc.SetActiveSite(req.Domain); err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, s.svc.State())
	})

	mux.HandleFunc("/api/sites/key", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Site   string `json:"site"`
			Module string `json:"module"`
			Key    string `json:"key"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		if err := s.svc.SetKey(req.Site, req.Module, req.Key); err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, s.svc.State())
	})

	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		site := normalizeDomain(r.URL.Query().Get("site"))
		mod := r.URL.Query().Get("module")
		files, err := s.svc.ListFiles(site, mod)
		if err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, files)
	})

	mux.HandleFunc("/api/file", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			site := normalizeDomain(r.URL.Query().Get("site"))
			mod := r.URL.Query().Get("module")
			file := r.URL.Query().Get("file")
			content, err := s.svc.ReadFile(site, mod, file)
			if err != nil {
				apiErr(w, err)
				return
			}
			apiOK(w, map[string]string{"content": content})
		case http.MethodPut:
			var req struct {
				Site    string `json:"site"`
				Module  string `json:"module"`
				File    string `json:"file"`
				Content string `json:"content"`
			}
			if err := decodeBody(r, &req); err != nil {
				apiErr(w, err)
				return
			}
			if err := s.svc.SaveFile(normalizeDomain(req.Site), req.Module, req.File, req.Content); err != nil {
				apiErr(w, err)
				return
			}
			apiOK(w, map[string]bool{"saved": true})
		default:
			apiErr(w, &methodError{r.Method})
		}
	})

	mux.HandleFunc("/api/download", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Site    string            `json:"site"`
			Module  string            `json:"module"`
			Options map[string]string `json:"options"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		res, err := s.svc.Download(r.Context(), normalizeDomain(req.Site), req.Module, req.Options)
		if err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, res)
	})

	mux.HandleFunc("/api/upload", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Site   string   `json:"site"`
			Module string   `json:"module"`
			Files  []string `json:"files"`
			Mode   string   `json:"mode"`
			DryRun bool     `json:"dry_run"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		res, err := s.svc.Upload(r.Context(), normalizeDomain(req.Site), req.Module, req.Files, req.Mode, req.DryRun)
		if err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, res)
	})

	mux.HandleFunc("/api/sync/download", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Site    string   `json:"site"`
			Modules []string `json:"modules"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		res, err := s.svc.SyncDownload(r.Context(), normalizeDomain(req.Site), req.Modules)
		if err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, res)
	})

	mux.HandleFunc("/api/sync/upload", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Site    string   `json:"site"`
			Modules []string `json:"modules"`
			Mode    string   `json:"mode"`
			DryRun  bool     `json:"dry_run"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		res, err := s.svc.SyncUpload(r.Context(), normalizeDomain(req.Site), req.Modules, req.Mode, req.DryRun)
		if err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, res)
	})

	mux.HandleFunc("/api/styles/delete", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Site string `json:"site"`
		}
		if err := decodeBody(r, &req); err != nil {
			apiErr(w, err)
			return
		}
		site := normalizeDomain(req.Site)
		key := s.svc.siteKey(site, "styles")
		if key == "" {
			apiErr(w, &methodError{"API key is not set for this section"})
			return
		}
		client := NewCommerceClient(site, key)
		if err := client.DeleteCSS(r.Context()); err != nil {
			apiErr(w, err)
			return
		}
		apiOK(w, map[string]bool{"deleted": true})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		b, err := fs.ReadFile(s.web, p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch {
		case strings.HasSuffix(p, ".html"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		case strings.HasSuffix(p, ".css"):
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case strings.HasSuffix(p, ".js"):
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		case strings.HasSuffix(p, ".json"):
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		case strings.HasSuffix(p, ".svg"):
			w.Header().Set("Content-Type", "image/svg+xml")
		}
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	})

	return mux
}

type methodError struct{ m string }

func (e *methodError) Error() string { return "method not allowed: " + e.m }
