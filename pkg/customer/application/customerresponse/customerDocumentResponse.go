package customerresponse

type CustomerDocumentResponse struct {
	ID                string `json:"id"`
	DocumentTypeID    string `json:"document_type_id"`
	Size              string `json:"size"`
	ContentType       string `json:"content_type"`
	FileName          string `json:"file_name"`
	Description       string `json:"description"`
	Base64            string `json:"base64"`
	RequestType       string `json:"request_type"`
	Category          string `json:"category"`
	DocumentType      string `json:"document_type"`
	Mandatory         bool   `json:"mandatory"`
	DocumentCheckList string `json:"document_check_list"`
}
