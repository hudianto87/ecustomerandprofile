package customerresponse

import "time"

type DocumentResponse struct {
	Index                int        `json:"index"`
	ID                   string     `json:"id"`
	DocumentTypeID       string     `json:"document_type_id"`
	Size                 string     `json:"size"`
	ContentType          string     `json:"content_type"`
	FileName             string     `json:"file_name"`
	Description          string     `json:"description"`
	Base64               string     `json:"base64"`
	DocumentTemplateCode string     `json:"document_template_code"`
	SignOffDate          *time.Time `json:"sign_off_date"`
}
