package v2inquirycustomerbankaccountapplicationrequest

type InquiryCustomerBank struct {
	ChannelId string `query:"channelID" validate:"required,min=1,max=10"`
	Cif       string `query:"CIF" validate:"required,min=1,max=16"`
}
