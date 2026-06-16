# ⚙️ Análise de Usinagem com IA - Centro 4.0 FIEMG

Um sistema inteligente desenvolvido para auxiliar na análise e orçamentação de projetos de usinagem. A aplicação recebe desenhos técnicos de peças, cruza com parâmetros de fabricação definidos pelo usuário e utiliza Inteligência Artificial local (DeepSeek VL2) para gerar estimativas precisas e código de máquina.

Desenvolvido no **Centro 4.0 FIEMG - Contagem/MG**.

## 🚀 Funcionalidades

- ** Leitura de Desenhos:** Suporte para upload de plantas e desenhos técnicos em PDF, PNG, JPG e DXF.
- ** Parametrização Flexível:** Configuração de material, tipo de máquina (ex: Fresadora CNC), quantidade, tolerâncias, acabamento e pós-processamento.
- ** Estimativas Automatizadas:** Cálculo inteligente de Tempo Estimado, Custo Estimado e Nível de Complexidade da peça.
- ** Geração de G-Code:** Criação de uma base de código G preliminar a partir da interpretação visual do desenho da peça pela IA.
- ** Exportação de Projetos:** Geração de relatórios consolidados em PDF contendo o descritivo técnico e orçamentário.
- ** Privacidade Total:** Inferência de IA rodando 100% localmente usando o modelo DeepSeek VL2, garantindo o sigilo industrial dos projetos.

## 🛠️ Tecnologias Utilizadas

* **Inteligência Artificial:** DeepSeek VL2 (Vision-Language Model) rodando localmente.
* **Backend:** Go (Golang)
* **Frontend/Views:** Go Templates (HTML/CSS/JS)
* **Gerenciamento de Dependências:** Go Modules (`go.mod`)

## Requisitos Funcionais (RF)

Estes são os comportamentos e funções que o sistema deve obrigatoriamente executar, mapeados diretamente da interface e do seu escopo:

* **RF01 - Upload de Desenhos Técnicos: O sistema deve permitir o upload de arquivos nos formatos PDF, PNG, JPG e DXF, com tamanho máximo de 10 MB.

* **RF02 - Configuração de Parâmetros de Material: O usuário deve poder selecionar o tipo de material da peça (ex: Alumínio 6061).

* **RF03 - Configuração de Parâmetros de Máquina: O usuário deve poder definir o tipo de máquina a ser utilizada (ex: Fresadora CNC 3 Eixos).

* **RF04 - Configuração de Especificações de Produção: O sistema deve coletar parâmetros de quantidade de peças, tolerância geral (ex: ISO 2768-m), exigência de acabamento (ex: Ra 1,6 um) e pós-processamento.

* **RF05 - Análise Multimodal com IA Local: O sistema deve enviar a imagem/desenho e os parâmetros selecionados para inferência em um modelo de IA local (DeepSeek VL2) sem envio de dados para nuvem.

* **RF06 - Estimativa de Projeto: O sistema deve calcular e exibir na tela os resultados da análise da IA, incluindo:

  -  Tempo Estimado de usinagem.

  -  Custo Estimado total.

  -  Nível de Complexidade da peça.

* **RF07 - Geração de Código G Base: O sistema deve gerar e exibir uma base de Código G (G-Code) correspondente à geometria identificada no desenho e à máquina selecionada.

* **RF08 - Cópia Rápida: O sistema deve possuir um botão para copiar todo o Código G gerado para a área de transferência do usuário.

* **RF09 - Exportação de Relatório: O sistema deve permitir a exportação de todos os resultados da análise (desenho, parâmetros, estimativas e código G) em um único documento PDF.

![alt text](image.png)