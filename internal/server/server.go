package server

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
)

var version atomic.Int64

// Reload tells open browser tabs to reload the page.
func Reload() { version.Add(1) }

// reloadScript polls the version and reloads the page when it changes.
const reloadScript = `<script>(()=>{let v;setInterval(async()=>{try{const r=await fetch("/__adocslides/version",{cache:"no-store"});const n=await r.text();if(v!==undefined&&n!==v)location.reload();v=n}catch(e){}},1000)})()</script>`

func injectReload(html []byte) []byte {
	if i := bytes.LastIndex(html, []byte("</body>")); i >= 0 {
		return append(html[:i:i], append([]byte(reloadScript), html[i:]...)...)
	}
	return append(html, reloadScript...)
}

func Serve(dir string, port int) error {
	files := http.FileServer(http.Dir(dir))
	mux := http.NewServeMux()
	mux.HandleFunc("/__adocslides/version", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, version.Load())
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.HasSuffix(p, "/") {
			p += "index.html"
		}
		if !strings.HasSuffix(p, ".html") {
			files.ServeHTTP(w, r)
			return
		}
		// http.Dir rejects paths that escape dir
		f, err := http.Dir(dir).Open(p)
		if err != nil {
			files.ServeHTTP(w, r)
			return
		}
		defer f.Close()
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(f); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(injectReload(buf.Bytes()))
	})
	return http.ListenAndServe(fmt.Sprintf("localhost:%d", port), mux)
}
