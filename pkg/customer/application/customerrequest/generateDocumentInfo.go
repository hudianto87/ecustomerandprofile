package customerrequest

type GenerateDocumentInfo struct {
	CustomerID   string                 `json:"customer_id"`
	DocumentCode string                 `json:"document_code"`
	DynamicData  map[string]interface{} `json:"dynamic_data"`
}
