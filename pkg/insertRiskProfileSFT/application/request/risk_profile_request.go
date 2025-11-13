package request

import (
	"E-CustomerAndProfile-Service/pkg/insertRiskProfileSFT/infrastructure/utils"
	"fmt"
	"time"
)

// Menangani pembuatan atau pembaruan profil risiko nasabah berdasarkan permintaan.
type InsertRiskProfileRequestSFT struct { //ID nasabah.
	ChannelID           string              `json:"channelID"`     //Kanal akses (contoh: CLICKS, GOMOB, dll.).
	RiskProfile         rRiskProfileRequest `json:"rRiskProfile"`  //Objek permintaan yang berisi data CIF dan kuesioner terkait profil risiko.
	ActionType          string              `json:"actionType"`    //Jenis tindakan (C untuk create, U untuk update).   //ID spesifik terkait tindakan seperti pendaftaran obligasi pemerintah (SG) atau lainnya.
	IsInvestmentAckMF   bool                `json:"IsRequestMF"`   //Boolean, menunjukkan apakah investasi reksa dana telah diakui.
	IsRequestGov        bool                `json:"IsRequestGov"`  //Boolean, menunjukkan apakah permintaan terkait obligasi pemerintah.
	IsInvestmentAckCORP bool                `json:"IsRequestCorp"` //Boolean, menunjukkan apakah investasi korporasi telah diakui.
	IsRequestDiaspora   bool                `json:"IsRequestDiaspora"`
	SalesCode           string              `json:"SalesCode"` //Kode sales yang terkait dengan nasabah.
}

type rRiskProfileRequest struct {
	Cif           string                            `json:"CIF"`
	CustomerId    int64                             `json:"CustomerID"`
	Questionnaire []questionnaireRiskProfileRequest `json:"_Questionnaire,omitempty"`
}

type questionnaireRiskProfileRequest struct {
	QuestionNo int    `json:"QuestionNo"`
	Answer     string `json:"Answer"`
	Type       string `json:"Type"`
}

type InsertRiskProfileServiceRequest struct {
	CustomerID          string                                   `json:"customer_id"`
	Name                string                                   `json:"name"`
	CIF                 string                                   `json:"cif"`
	Category            string                                   `json:"category"`
	Score               int                                      `json:"score"`
	Profile             string                                   `json:"profile"`
	Status              string                                   `json:"status"`
	EffectiveDate       time.Time                                `json:"effective_date"`
	ExpiryDate          time.Time                                `json:"expired_date"`
	GroupNameQuestionId string                                   `json:"group_name_question_id"`
	GroupNameProfileId  string                                   `json:"group_name_profile_id"`
	AgreedRiskProfile   string                                   `json:"agreed_risk_profile"`
	Questionary         []QuestionnaireRiskProfileServiceRequest `json:"questionary"`
}

type QuestionnaireRiskProfileServiceRequest struct {
	CustomerType  string                                          `json:"customer_type"`
	QuestionTitle string                                          `json:"question_title"`
	QuestionText  string                                          `json:"question_text"`
	Remarks       string                                          `json:"remarks"`
	Status        string                                          `json:"status"`
	Details       []QuestionnaireRiskProfileServiceDetailsRequest `json:"details"`
}

type QuestionnaireRiskProfileServiceDetailsRequest struct {
	Id         string `json:"id"`
	Number     int    `json:"number"`
	AnswerText string `json:"answer_text"`
	Value      int    `json:"value"`
	Remarks    string `json:"remarks"`
	Status     string `json:"status"`
	Selected   bool   `json:"selected"`
}

// validasi data yang diterima dari request
func (r InsertRiskProfileRequestSFT) Validate() error {
	if r.ChannelID == "" {
		return fmt.Errorf("ChannelID is required")
	}
	//channel id must be in uppercase
	if utils.ToUpperCase(r.ChannelID) != r.ChannelID {
		return fmt.Errorf("ChannelID must be in uppercase")
	}

	if r.RiskProfile.Cif == "" {
		return fmt.Errorf("CIF is required")
	}
	if r.RiskProfile.CustomerId < 0 {
		return fmt.Errorf("CustomerID is required")
	}

	if r.ActionType == "" {
		return fmt.Errorf("ActionType is required")
	}
	//action type must be C or U
	if r.ActionType != "C" && r.ActionType != "U" {
		return fmt.Errorf("ActionType must be C or U")
	}
	return nil
}
