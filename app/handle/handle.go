package handle

import (
	"html/template"
	"net/http"
)

type PageData struct {
	Title string
}

//Carregar a página index.html
func IndexPage() {

	//Rota para arquivos CSS
	fs := http.FileServer(http.Dir("templates/css"))
	http.Handle("/css/", http.StripPrefix("/css/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		tmpl := template.Must(template.ParseFiles("templates/index.html"))
		data := PageData{Title: "Centro 4.0 FIEMG - Analise de Usinagem IA"}
		tmpl.Execute(w, data)
	})
}