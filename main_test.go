package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}

	for _, v := range requests {
		resp := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, v, nil)
		handler.ServeHTTP(resp, req)
		require.Equal(t, http.StatusOK, resp.Code, "request: %s", v)
	}
}

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe",
		"/cafe?city=",
		"/cafe?city=spb",
		"/cafe?city=moscow&count=NaN",
		"/cafe?city=moscow&count=-5",
	}

	for _, v := range requests {
		resp := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, v, nil)
		handler.ServeHTTP(resp, req)
		require.Equal(t, http.StatusBadRequest, resp.Code, "request: %s", v)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	total := len(cafeList["moscow"])
	min := func(a, b int) int {
		if a < b {
			return a
		}
		return b
	}

	type tc struct {
		count int
		want  int
	}
	cases := []tc{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(100, total)},
	}

	for _, c := range cases {
		target := "/cafe?city=moscow&count=" + url.QueryEscape(strconv.Itoa(c.count))

		resp := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code, "request: %s", target)

		body, _ := io.ReadAll(resp.Body)
		s := strings.TrimSpace(string(body))
		var got int
		if s == "" {
			got = 0
		} else {
			got = len(strings.Split(s, ","))
		}
		assert.Equal(t, c.want, got, "request: %s, body: %q", target, s)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	type tc struct {
		search    string
		wantCount int
	}
	cases := []tc{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, c := range cases {
		target := "/cafe?city=moscow&search=" + url.QueryEscape(c.search)

		resp := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		handler.ServeHTTP(resp, req)

		require.Equal(t, http.StatusOK, resp.Code, "request: %s", target)

		body, _ := io.ReadAll(resp.Body)
		s := strings.TrimSpace(string(body))

		if c.wantCount == 0 {
			assert.Equal(t, "", s, "expected empty body for search=%q", c.search)
			continue
		}

		parts := strings.Split(s, ",")
		assert.Equal(t, c.wantCount, len(parts), "request: %s, body: %q", target, s)

		for _, name := range parts {
			assert.Contains(t, strings.ToLower(name), strings.ToLower(c.search), "result must contain substring")
		}
	}
}
