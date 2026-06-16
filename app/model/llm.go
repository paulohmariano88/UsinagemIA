package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const OLLAMA = "http://localhost:11434/api/generate"

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	Images []string `json:"images,omitempty"`
}

type OllamaResponse struct {
	Model    string `json:"model"`
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func createPrompt(proj *Project) string {
	var builder strings.Builder

		// 1. PAPEL + CONTEXTO CLARO
		builder.WriteString(`Você é um engenheiro de manufatura sênior com 20 anos de experiência em usinagem CNC.
					Sua tarefa é analisar um desenho técnico e parâmetros de fabricação para gerar uma estimativa técnica precisa, além de um G-CODE base.
					Seja direto, realista e baseie-se em dados reais de manufatura.
					`)

		// 2. PARÂMETROS (sem markdown bold — modelos VL lêem melhor sem **)
		builder.WriteString("=== PARÂMETROS DE FABRICAÇÃO ===\n")
		fmt.Fprintf(&builder, "Material: %s\n", proj.Material)
		fmt.Fprintf(&builder, "Máquina: %s\n", proj.TypeMachine)
		fmt.Fprintf(&builder, "Quantidade de peças: %d\n", proj.NumberOfPieces)
		fmt.Fprintf(&builder, "Tolerância: %s\n", proj.Tolerance)
		fmt.Fprintf(&builder, "Acabamento superficial: %s\n", proj.Finish)
		fmt.Fprintf(&builder, "Pós-processamento: %s\n\n", proj.PostProcessing)

		// 3. INSTRUÇÃO DE VISÃO EXPLÍCITA
		builder.WriteString("=== DESENHO TÉCNICO ===\n")
		builder.WriteString("Analise a imagem anexada e identifique:\n")
		builder.WriteString("- Geometria geral da peça (forma, furos, cavidades, roscas)\n")
		builder.WriteString("- Dimensões visíveis e cotas\n")
		builder.WriteString("- Operações de usinagem necessárias\n")
		builder.WriteString("- Fixação e número de setups estimados\n\n")

		// 4. TAREFA COM CRITÉRIOS OBJETIVOS
		builder.WriteString("=== SUA TAREFA ===\n")
		builder.WriteString("Com base no desenho e nos parâmetros acima, estime:\n\n")

		builder.WriteString("TEMPO DE EXECUÇÃO:\n")
		builder.WriteString("- Considere: setup, usinagem, troca de ferramentas, inspeção\n")
		builder.WriteString("- Para lotes: calcule tempo unitário x quantidade + setup fixo\n")
		builder.WriteString("- Expresse em horas (ex: 3.5 horas, 12 horas)\n\n")

		builder.WriteString("CUSTO DE FABRICAÇÃO:\n")
		builder.WriteString("- Taxa máquina CNC 3 eixos: R$ 120-180/hora\n")
		builder.WriteString("- Taxa máquina CNC 5 eixos: R$ 250-350/hora\n")
		builder.WriteString("- Taxa torno CNC: R$ 80-130/hora\n")
		builder.WriteString("- Inclua: material bruto, ferramental, mão de obra, pós-processo\n")
		builder.WriteString("- Expresse em Reais (ex: R$ 850,00)\n\n")

		builder.WriteString("COMPLEXIDADE:\n")
		builder.WriteString("- Baixa: geometria simples, 1 setup, tolerâncias normais\n")
		builder.WriteString("- Média: múltiplos setups ou tolerâncias finas\n")
		builder.WriteString("- Alta: 5 eixos, geometria complexa, tolerâncias críticas ou acabamentos especiais\n\n")
		builder.WriteString("G-CODE:\n")
		builder.WriteString("- Gere um G-Code base para a operação principal identificada no desenho,  não resuma, entregue o código junto com as outras instruções.\n")
		builder.WriteString("- Use sintaxe padrão Fanuc/HAAS\n")
		builder.WriteString("- Inclua: header, definição de ferramentas, operação principal, footer\n")
		builder.WriteString("- Considere o tipo de máquina selecionada\n")
		builder.WriteString("- Adicione comentários explicativos em cada bloco\n\n")

		// 5. OUTPUT ESTRITO
		builder.WriteString("=== FORMATO DE RESPOSTA ===")
		builder.WriteString("Responda APENAS com JSON válido, sem texto antes ou depois, sem markdown, no G-CODE Use sintaxe padrão Fanuc/HAAS. Inclua: header, definição de ferramentas, operação principal e footer O campo 'gcode' DEVE ser gerado como uma string contínua em uma única linha. Use o caractere de escape literal \n para separar as linhas de comando e NUNCA quebre a linha fisicamente dentro do JSON")
		builder.WriteString(`{
							"project": "descrição resumida da peça identificada no desenho",
							"estimated_time": "X horas",
							"estimated_cost": "R$ X.XXX,XX",
							"complexity": "Baixa | Média | Alta",
							"complexity_reason": "motivo objetivo em 1 frase",
							"operations": ["lista", "de", "operações", "identificadas"],
							"comments": "observações relevantes ou riscos de fabricação"
							"gcode": ""
							}`)

    return builder.String()
}


func LLMRequest(proj *Project) (OllamaResponse, error) {
	oll := OllamaRequest{
		Model: "qwen2.5vl:7b",
		Prompt: createPrompt(proj),
		Images: []string{proj.Image},
		Stream: false,
	}

	var ollamaResp OllamaResponse

	jsonData, err := json.Marshal(oll)
	if err != nil {
		return ollamaResp, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := http.Post(OLLAMA, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return ollamaResp, fmt.Errorf("failed to connect to Ollama: %w", err)
	}
	defer resp.Body.Close()

	// 3. Verifica se o Ollama retornou algum status de erro (ex: 404, 500)
	if resp.StatusCode != http.StatusOK {
		return ollamaResp, fmt.Errorf("ollama returned unexpected status: %s", resp.Status)
	}

	// 4. Decodifica a resposta JSON do Ollama para a nossa struct de resposta
	err = json.NewDecoder(resp.Body).Decode(&ollamaResp)
	if err != nil {
		return ollamaResp, fmt.Errorf("failed to decode ollama response: %w", err)
	}

	return ollamaResp, nil

}