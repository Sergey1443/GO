
package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type Bookmark struct {
	URL     string
	Comment string
}

var bookmarks = make(map[string]Bookmark)
var mutex sync.RWMutex

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		mutex.RLock()
		defer mutex.RUnlock()

		searchQuery := r.URL.Query().Get("search")

		fmt.Fprintf(w, "<!DOCTYPE html><html><head>")
		fmt.Fprintf(w, `<meta charset="UTF-8"><title>Закладки</title>`)
		fmt.Fprintf(w, "</head><body>")

		fmt.Fprintf(w, "<h1>Мои закладки</h1>")

		fmt.Fprintf(w, `<form action="/add" method="POST">`)
		fmt.Fprintf(w, `Название<br><input type="text" name="name" required><br><br>`)
		fmt.Fprintf(w, `Адрес<br><input type="text" name="url" required><br><br>`)
		fmt.Fprintf(w, `Комментарий<br><input type="text" name="comment"><br><br>`)
		fmt.Fprintf(w, `<button type="submit">Добавить</button>`)
		fmt.Fprintf(w, `</form>`)

		fmt.Fprintf(w, "<h2>Список закладок</h2>")

		fmt.Fprintf(w, `<form action="/" method="GET">`)
		fmt.Fprintf(w, `<input type="text" name="search" placeholder="Поиск" value="%s">`,
			html.EscapeString(searchQuery))
		fmt.Fprintf(w, `<button type="submit">Найти</button>`)
		fmt.Fprintf(w, `</form>`)

		displayedBookmarks := make(map[string]Bookmark)

		if searchQuery != "" {
			for name, info := range bookmarks {
				if strings.Contains(strings.ToLower(name), strings.ToLower(searchQuery)) {
					displayedBookmarks[name] = info
				}
			}
		} else {
			displayedBookmarks = bookmarks
		}

		if len(displayedBookmarks) == 0 {
			fmt.Fprintf(w, "<p>Список пуст</p>")
		} else {
			fmt.Fprintf(w, "<ul>")

			for name, info := range displayedBookmarks {
				href := info.URL

				if !strings.HasPrefix(strings.ToLower(href), "http://") &&
					!strings.HasPrefix(strings.ToLower(href), "https://") {
					href = "http://" + href
				}

				displayURL := info.URL
				if decoded, err := url.PathUnescape(info.URL); err == nil {
					displayURL = decoded
				}

				fmt.Fprintf(w, `<li><b>%s</b>: <a href="%s" target="_blank" rel="noopener noreferrer">%s</a> `,
					html.EscapeString(name),
					html.EscapeString(href),
					html.EscapeString(displayURL))

				if info.Comment != "" {
					fmt.Fprintf(w, "(%s)", html.EscapeString(info.Comment))
				}

				fmt.Fprintf(w, `<form action="/delete" method="POST" style="display:inline;">`)
				fmt.Fprintf(w, `<input type="hidden" name="name" value="%s">`,
					html.EscapeString(name))
				fmt.Fprintf(w, `<button type="submit">Удалить</button>`)
				fmt.Fprintf(w, `</form></li>`)
			}

			fmt.Fprintf(w, "</ul>")
		}

		fmt.Fprintf(w, "</body></html>")
	})

	http.HandleFunc("/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimSpace(r.FormValue("name"))
		address := strings.TrimSpace(r.FormValue("url"))
		comment := strings.TrimSpace(r.FormValue("comment"))

		if name != "" && address != "" {
			mutex.Lock()
			bookmarks[name] = Bookmark{
				URL:     address,
				Comment: comment,
			}
			mutex.Unlock()
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		name := r.FormValue("name")

		if name != "" {
			mutex.Lock()
			delete(bookmarks, name)
			mutex.Unlock()
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	fmt.Println("Откройте сайт: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
