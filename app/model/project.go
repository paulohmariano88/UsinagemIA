package model



type Project struct {

	ID int `json:"id"`
	Material string `json:"material"`
	TypeMachine string `json:"type_machine"`
	NumberOfPieces int `json:"number_of_pieces"`
	Tolerance string `json:"tolerance"`
	Finish string `json:"finish"`
	PostProcessing string `json:"post_processing"`
	Image string `json:"image"`
}

type AnalysisResult struct {
	Project string `json:"project"`
	EstimatedTime string `json:"estimated_time"`
	EstimatedCost string `json:"estimated_cost"`
	Complexity string `json:"complexity"`
	ComplexityReason string `json:"complexity_reason"`
	Operations []string `json:"operations"`
	Comments string `json:"comments"`
	GCODE string `json:"gcode"`
}