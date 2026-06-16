package model


type Material struct {

	ID int `json:"id"`
	Material string `json:"material"`
}

type TypeMachine struct {
	ID int `json:"id"`
	TypeMachine string `json:"type_machine"`
}

type Tolerance struct {
	ID int `json:"id"`
	Tolerance string `json:"tolerance"`
}

type Finish struct {
	ID int `json:"id"`
	Finish string `json:"finish"`
}

type PostProcessing struct {
	ID int `json:"id"`
	PostProcessing string `json:"post_processing"`
}

