package utils

import (
	"fmt"
	"html/template"
	"net/http"
)

func CheckIfPath(w http.ResponseWriter, r *http.Request, path string) {
	if r.URL.Path != path {
		fmt.Println("Error: "+r.URL.Path, path)
		http.NotFound(w, r)
		return
	}
}

var (
	EmptyFuncMap = template.FuncMap{}
	EmptyStruct  = struct{}{}
)
