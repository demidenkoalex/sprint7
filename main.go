
package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"
)

var cafeList = map[string][]string{
	"moscow": {"Мир кофе", "Сладкоежка", "Кофе и завтраки", "Сытый студент", "Ложка и вилка"},
	"tula":   {"Пир и мир", "Красиво есть не запретишь", "Поздний завтрак"},
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func mainHandle(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/cafe" {
		http.NotFound(w, req)
		return
	}

	q := req.URL.Query()
	city := q.Get("city")
	if city == "" {
		http.Error(w, "city is required", http.StatusBadRequest)
		return
	}
	cafe, ok := cafeList[city]
	if !ok {
		http.Error(w, "unknown city", http.StatusBadRequest)
		return
	}

	// default: all cafés
	count := len(cafe)
	if cstr := q.Get("count"); cstr != "" {
		n, err := strconv.Atoi(cstr)
		if err != nil || n < 0 {
			http.Error(w, "bad count", http.StatusBadRequest)
			return
		}
		count = n
	}

	if s := q.Get("search"); s != "" {
		needle := strings.ToLower(s)
		found := make([]string, 0, len(cafe))
		for _, name := range cafe {
			if strings.Contains(strings.ToLower(name), needle) {
				found = append(found, name)
			}
		}
		cafe = found
	}

	count = min(count, len(cafe))
	answer := strings.Join(cafe[:count], ",")
	io.WriteString(w, answer)
}

func main() {
	http.HandleFunc(`/cafe`, mainHandle)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
