package sbninquiryinvestorrequest

type Sbninquiryinvestorrequest struct {
	ChannelID string `validate:"required"`
	CIF       string `validate:"required"`
}
