package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type CommerceClient struct {
	BaseURL string
	Key     string
	HTTP    *http.Client
}

func NewCommerceClient(domain, key string) *CommerceClient {
	base := domain
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "https://" + base
	}
	return &CommerceClient{
		BaseURL: strings.TrimRight(base, "/") + "/api/commerce/",
		Key:     strings.TrimSpace(key),
		HTTP:    &http.Client{Timeout: 300 * time.Second},
	}
}

func (c *CommerceClient) do(ctx context.Context, method, path string, body []byte, contentType string, query url.Values) (int, []byte, error) {
	u := c.BaseURL + strings.TrimLeft(path, "/")
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	if contentType == "" {
		contentType = "application/json"
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("User-Agent", "Boostore-Go/1.0")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := ""
		var m map[string]any
		if json.Unmarshal(raw, &m) == nil {
			if e, ok := m["error"]; ok && e != nil {
				switch v := e.(type) {
				case string:
					msg = v
				default:
					bb, _ := json.Marshal(v)
					msg = string(bb)
				}
			}
			if msg == "" {
				if e, ok := m["message"].(string); ok {
					msg = e
				}
			}
		}
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return resp.StatusCode, raw, fmt.Errorf("%s", msg)
	}
	return resp.StatusCode, raw, nil
}

func (c *CommerceClient) doJSON(ctx context.Context, method, path string, payload any, query url.Values) (map[string]any, error) {
	var body []byte
	var err error
	if payload != nil {
		body, err = json.Marshal(payload)
		if err != nil {
			return nil, err
		}
	}
	_, raw, err := c.do(ctx, method, path, body, "application/json", query)
	if err != nil {
		return nil, err
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("invalid API JSON: %w", err)
	}
	if e, ok := data["error"]; ok && e != nil {
		if s, ok := e.(string); ok && s != "" {
			return nil, fmt.Errorf("%s", s)
		}
	}
	return data, nil
}

func listFromResponse(data map[string]any, listKey string) []map[string]any {
	candidates := []string{listKey, "results", "articles", "categories", "products", "pages", "blocks", "comments", "producers", "collections"}
	for _, key := range candidates {
		v, ok := data[key]
		if !ok {
			continue
		}
		switch arr := v.(type) {
		case []any:
			out := make([]map[string]any, 0, len(arr))
			for _, it := range arr {
				if m, ok := it.(map[string]any); ok {
					out = append(out, m)
				}
			}
			return out
		case map[string]any:
			return []map[string]any{arr}
		}
	}
	return nil
}

func (c *CommerceClient) GetList(ctx context.Context, path, listKey string, query url.Values) ([]map[string]any, int, int, error) {
	data, err := c.doJSON(ctx, http.MethodGet, path, nil, query)
	if err != nil {
		return nil, 0, 0, err
	}
	items := listFromResponse(data, listKey)
	total := len(items)
	if v, ok := data["total"].(float64); ok {
		total = int(v)
	}
	pages := 1
	if v, ok := data["total_pages"].(float64); ok && v > 1 {
		pages = int(v)
	}
	return items, total, pages, nil
}

func (c *CommerceClient) SendBatch(ctx context.Context, method, path, envelope string, payloads []map[string]any) (map[string]any, error) {
	body := map[string]any{envelope: payloads}
	return c.doJSON(ctx, method, path, body, nil)
}

func (c *CommerceClient) DownloadCSS(ctx context.Context) (string, error) {
	_, raw, err := c.do(ctx, http.MethodGet, "styles/css", nil, "", nil)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (c *CommerceClient) UploadCSS(ctx context.Context, css string) error {
	_, raw, err := c.do(ctx, http.MethodPut, "styles", []byte(css), "text/css", nil)
	if err != nil {
		return err
	}
	var data map[string]any
	if json.Unmarshal(raw, &data) == nil {
		if e, ok := data["error"]; ok && e != nil {
			if s, ok := e.(string); ok && s != "" {
				return fmt.Errorf("%s", s)
			}
		}
	}
	return nil
}

func (c *CommerceClient) DeleteCSS(ctx context.Context) error {
	_, _, err := c.do(ctx, http.MethodDelete, "styles", nil, "", nil)
	return err
}
