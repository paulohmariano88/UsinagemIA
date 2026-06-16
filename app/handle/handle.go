package handle

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"usinagemia/model"
)

const TEMPLATE_INDEX = "templates/index.html"

type PageData struct {
	Title string
}

//Carregar a página index.html
func IndexPage() {
	//Rota para arquivos CSS
	fs := http.FileServer(http.Dir("templates/css"))
	http.Handle("/css/", http.StripPrefix("/css/", fs))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		tmpl := template.Must(template.ParseFiles(TEMPLATE_INDEX))
		data := PageData{Title: "Centro 4.0 FIEMG - Analise de Usinagem IA"}
		tmpl.Execute(w, data)
	})
}

func AnalisysHandle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost{
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	contentType := r.Header.Get("Content-Type")
    fmt.Println("Content-Type recebido:", contentType)
	// Aloca até 10MB na memória para processar a imagem do upload
    if err := r.ParseMultipartForm(32 << 20); err != nil {
        http.Error(w, "Erro ao processar formulário multipart", http.StatusBadRequest)
        return
    }

	var projectObject model.Project

	projectObject.ID = int(rand.Int64N(100000000))
	projectObject.Material = 	r.FormValue("material")
	projectObject.TypeMachine = r.FormValue("type_machine")	
	projectObject.NumberOfPieces = serviceConvertToInt(r.FormValue("number_of_pieces"))
	projectObject.Tolerance = r.FormValue("tolerance")
	projectObject.Finish = r.FormValue("finish")
	projectObject.PostProcessing = r.FormValue("post_processing")

	base64Image, err := encodeFormFile(r.FormFile("draw_image"))
	if err != nil {
		fmt.Print("Error processing image: ", err)
		http.Error(w, "Failed to process image", http.StatusBadRequest)
		return
	}
	projectObject.Image = base64Image

	fmt.Print("Projeto recebido: ", projectObject)
	response, err  := model.LLMRequest(&projectObject)
	
	if err != nil{
		http.Error(w, "Failed to process project", http.StatusInternalServerError)
		return
	}

	cleannerJSON := serviceCleanString(response.Response)
	var dataResult model.AnalysisResult
	fmt.Print(cleannerJSON)
	err = json.Unmarshal([]byte(cleannerJSON), &dataResult)

	if err != nil {
		fmt.Print("Error parsing JSON response: ", err)
		http.Error(w, "Failed to parse response", http.StatusInternalServerError)
		return
	}

	fmt.Print("Resposta da LLM: ", response)
	
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl, err := template.ParseFiles(TEMPLATE_INDEX)
	if err != nil {
		http.Error(w, "Failed to load template", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, dataResult)

	if err != nil {
		fmt.Println("Error executing template:", err)
		http.Error(w, "Failed to render response", http.StatusInternalServerError)
		return	
	}
}

func serviceConvertToInt(nums string) int{
	if nums != "" {
		num, err := strconv.Atoi(nums)
		if err != nil {
			return 0
		}		
		return num
	}
	return 0
}

func serviceCleanString(rawJSON string) string {
	rawJSON = strings.TrimSpace(rawJSON)
	rawJSON = strings.TrimPrefix(rawJSON, "```json")
    rawJSON = strings.TrimSuffix(rawJSON, "```")
    rawJSON = strings.ReplaceAll(rawJSON, "\r\n", "\\n")
	rawJSON = strings.ReplaceAll(rawJSON, "\n", "\\n")
	// CORREÇÃO EXTRA: Às vezes, o ReplaceAll substitui as quebras de chaves do próprio JSON 
	// (ex: {\n "project"). Vamos consertar as chaves principais para o formato original:
	rawJSON = strings.ReplaceAll(rawJSON, "{\\n", "{\n")
	rawJSON = strings.ReplaceAll(rawJSON, "\\n}", "\n}")
	rawJSON = strings.ReplaceAll(rawJSON, ",\\n", ",\n")	
	rawJSON = strings.TrimSpace(rawJSON)

	return rawJSON
}

func encodeFormFile(file multipart.File, _ *multipart.FileHeader, err error) (string, error) {
	// Se o r.FormFile já retornou um erro (ex: arquivo não enviado), repassa ele
	if err != nil {
		return "", err
	}
	defer file.Close() // Fecha o arquivo automaticamente após ler

	bytes, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}