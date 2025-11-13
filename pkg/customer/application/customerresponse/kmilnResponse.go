package customerresponse

type KMILNResponse struct {
	Index        int    `json:"index"`
	ID           string `json:"id"`
	KMILNNumber  string `json:"kmiln_number"`
	NamaDepan    string `json:"front_name_kmiln"`
	NamaBelakang string `json:"last_name_kmiln"`
	Nationality  string `json:"kmiln_nationality"`
	IssuedDate   string `json:"kmiln_issued_date"`
	ExpiredDate  string `json:"kmiln_expired_date"`
	KMILNStatus  string `json:"kmiln_status"`
}
