package utils

import (
	"fmt"
	"net/http"
	"text/template"
)

func ParseTemplateFiles(w http.ResponseWriter, templateName string, context any, funcToTemplate template.FuncMap, files ...string) {
	ts, tmplErr := template.ParseFiles(files...)

	if tmplErr != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error template files", tmplErr)
		return
	}

	if funcToTemplate != nil {
		ts = ts.Funcs(funcToTemplate)
	}

	execTmplError := ts.ExecuteTemplate(w, templateName, context)

	if execTmplError != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error executing template", execTmplError)
		return
	}
}

func TransformToTemplateFuncMap(key string, f interface{}) template.FuncMap {
	return template.FuncMap{
		key: f,
	}
}