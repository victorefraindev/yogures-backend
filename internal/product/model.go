package product

type Product struct {
	Id          string  `json:"id" `
	Name        string  `json:"name" `
	Price       float64 `json:"price"`
	Description string  `json:"description" `
	Category    string  `json:"category" `
	Liters      float64 `json:"liters" `
	ProductImg  string  `json:"productImg" `
	Size		string 	`json:"size" `
	RelatedId	string 	`json:"relatedId" `
	Status      bool    `json:"status" `
}

type RelationateProduct struct {
	Id          string  `json:"id" `
	Related_id  string  `json:"related_id" `
}
