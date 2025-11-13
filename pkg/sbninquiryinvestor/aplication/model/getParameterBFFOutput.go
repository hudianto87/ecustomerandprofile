package sbninquiryinvestormodel

type GetParameterBFFOutput struct {
	ID                 string   `json:"id"`
	ReferenceGroupName string   `json:"reference_group_name"`
	Details            []Detail `json:"details"`
}

type Detail struct {
	Value     string `json:"value"`
	Display   string `json:"display"`
	AltValue1 string `json:"alt_value_1"`
	AltValue2 string `json:"alt_value_2"`
	AltValue3 string `json:"alt_value_3"`
}
