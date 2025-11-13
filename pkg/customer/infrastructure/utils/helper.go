package utils

import (
	"E-CustomerAndProfile-Service/pkg/customer/application/customerrequest"
	"E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	"strings"
)

func ToUpperCase(str string) string {
	return strings.ToUpper(str)
}

func ConvertCustomerResponseToCreateInfo(resp customerresponse.CustomerResponse, salesID string) customerrequest.CreateCustomerInfo {
	return customerrequest.CreateCustomerInfo{
		InvestorType:        "Individual",
		CIF:                 resp.CIF,
		SalesID:             salesID,
		SIDRequestID:        resp.SIDRequestName,
		DividenInvestType:   resp.DividenInvestType,
		FirstName:           resp.FirstName,
		MiddleName:          resp.MiddleName,
		LastName:            resp.LastName,
		FullName:            resp.FullName,
		NickName:            resp.NickName,
		FamilyName:          resp.FamilyName,
		CustomerTypeID:      resp.CustomerTypeID,
		ReferenceNumber:     resp.ReferenceNumber,
		ExternalUnitHolder:  resp.ExternalUnitHolder,
		SegmentID:           resp.SegmentID,
		TierID:              resp.TierID,
		AMLWatchlist:        resp.AMLWatchlist,
		AriaEnabled:         resp.AriaEnabled,
		PlaceOfBirth:        resp.PlaceOfBirth,
		DateOfBirth:         resp.DateOfBirth,
		NationalityID:       resp.NationalityID,
		ReligionID:          resp.ReligionID,
		MotherMaidenName:    resp.MotherMaidenName,
		SpousesName:         resp.SpousesName,
		Gender:              resp.Gender,
		NumberOfDependent:   resp.NumberOfDependent,
		LastEducation:       resp.LastEducation,
		MaritalStatusID:     resp.MaritalStatusID,
		TitleBeforeName:     resp.TitleBeforeNameID,
		TitleAfterName:      resp.TitleAfterNameID,
		Beneficiary:         resp.Beneficiary,
		MinimalInvestment:   resp.MinimalInvestment,
		MinimalTimePeriod:   resp.MinimalTimePeriod,
		IsHighRisk:          &resp.IsHighRisk,
		Remarks:             resp.Remarks,
		Status:              resp.Status,
		PreferredLanguageID: resp.PreferredLanguageID,
		EmployeeStatus:      resp.EmployeeStatus,

		// Business Information
		CompanyCharacteristicID:     resp.CompanyCharacteristicID,
		CompanyTypeID:               resp.CompanyTypeID,
		PlaceOfEstablishmentID:      resp.PlaceOfEstablishmentID,
		DateOfEstablishment:         resp.DateOfEstablishment,
		ChangingDate:                resp.ChangingDate,
		LastAmendmentNo:             resp.LastAmendmentNo,
		DeedOfEstablishmentNumber:   resp.DeedOfEstablishmentNumber,
		EstablishmentDate:           resp.EstablishmentDate,
		DomicileID:                  resp.DomicileID,
		LocalPercentage:             resp.LocalPercentage,
		ForeignPercentage:           resp.ForeignPercentage,
		NotaryName:                  resp.NotaryName,
		NotaryAt:                    resp.NotaryAt,
		NotaryName2:                 resp.NotaryName2,
		NotaryAt2:                   resp.NotaryAt2,
		TotalAsset1stYear:           resp.TotalAsset1stYear,
		TotalAsset2ndYear:           resp.TotalAsset2ndYear,
		TotalAsset3rdYear:           resp.TotalAsset3rdYear,
		TotalIncome1stYear:          resp.TotalIncome1stYear,
		TotalIncome2ndYear:          resp.TotalIncome2ndYear,
		TotalIncome3rdYear:          resp.TotalIncome3rdYear,
		TotalOperatingIncome1stYear: resp.TotalOperatingIncome1stYear,
		TotalOperatingIncome2ndYear: resp.TotalOperatingIncome2ndYear,
		TotalOperatingIncome3rdYear: resp.TotalOperatingIncome3rdYear,
		TotalNetProfit1stYear:       resp.TotalNetProfit1stYear,
		TotalNetProfit2ndYear:       resp.TotalNetProfit2ndYear,
		TotalNetProfit3rdYear:       resp.TotalNetProfit3rdYear,

		// Complex/nested structs
		Occupation:      ConvertOccupation(resp.Occupation),
		CustomerAccount: ConvertCustomerAccounts(resp.CustomerAccount),
		BankAccounts:    ConvertBankAccounts(resp.BankAccounts),
		Correspondences: ConvertCorrespondences(resp.Correspondences),
		Identitys:       ConvertIdentities(resp.Identitys),

		//	helper echannel
		SourceSystemID: resp.SourceSystemID,
	}
}

func ConvertCustomerResponseToUpdateInfo(resp customerresponse.CustomerResponse) customerrequest.UpdateCustomerInfo {
	return customerrequest.UpdateCustomerInfo{
		ID:                  resp.ID,
		InvestorType:        resp.InvestorType,
		CIF:                 resp.CIF,
		DividenInvestType:   resp.DividenInvestType,
		FirstName:           resp.FirstName,
		MiddleName:          resp.MiddleName,
		LastName:            resp.LastName,
		FullName:            resp.FullName,
		NickName:            resp.NickName,
		FamilyName:          resp.FamilyName,
		CustomerTypeID:      resp.CustomerTypeID,
		ReferenceNumber:     resp.ReferenceNumber,
		ExternalUnitHolder:  resp.ExternalUnitHolder,
		SegmentID:           resp.SegmentID,
		TierID:              resp.TierID,
		AMLWatchlist:        &resp.AMLWatchlist,
		AriaEnabled:         &resp.AriaEnabled,
		PlaceOfBirth:        resp.PlaceOfBirth,
		DateOfBirth:         resp.DateOfBirth,
		NationalityID:       resp.NationalityID,
		ReligionID:          resp.ReligionID,
		MotherMaidenName:    resp.MotherMaidenName,
		SpousesName:         resp.SpousesName,
		Gender:              resp.Gender,
		NumberOfDependent:   resp.NumberOfDependent,
		LastEducation:       resp.LastEducation,
		MaritalStatusID:     resp.MaritalStatusID,
		TitleBeforeName:     resp.TitleBeforeNameID,
		TitleAfterName:      resp.TitleAfterNameID,
		Beneficiary:         resp.Beneficiary,
		MinimalInvestment:   resp.MinimalInvestment,
		MinimalTimePeriod:   resp.MinimalTimePeriod,
		IsHighRisk:          &resp.IsHighRisk,
		Remarks:             resp.Remarks,
		Status:              resp.Status,
		PreferredLanguageID: resp.PreferredLanguageID,
		EmployeeStatus:      resp.EmployeeStatus,

		// Business Information
		CompanyCharacteristicID:     resp.CompanyCharacteristicID,
		CompanyTypeID:               resp.CompanyTypeID,
		PlaceOfEstablishmentID:      resp.PlaceOfEstablishmentID,
		DateOfEstablishment:         resp.DateOfEstablishment,
		ChangingDate:                resp.ChangingDate,
		LastAmendmentNo:             resp.LastAmendmentNo,
		DeedOfEstablishmentNumber:   resp.DeedOfEstablishmentNumber,
		EstablishmentDate:           resp.EstablishmentDate,
		DomicileID:                  resp.DomicileID,
		LocalPercentage:             resp.LocalPercentage,
		ForeignPercentage:           resp.ForeignPercentage,
		NotaryName:                  resp.NotaryName,
		NotaryAt:                    resp.NotaryAt,
		NotaryName2:                 resp.NotaryName2,
		NotaryAt2:                   resp.NotaryAt2,
		TotalAsset1stYear:           resp.TotalAsset1stYear,
		TotalAsset2ndYear:           resp.TotalAsset2ndYear,
		TotalAsset3rdYear:           resp.TotalAsset3rdYear,
		TotalIncome1stYear:          resp.TotalIncome1stYear,
		TotalIncome2ndYear:          resp.TotalIncome2ndYear,
		TotalIncome3rdYear:          resp.TotalIncome3rdYear,
		TotalOperatingIncome1stYear: resp.TotalOperatingIncome1stYear,
		TotalOperatingIncome2ndYear: resp.TotalOperatingIncome2ndYear,
		TotalOperatingIncome3rdYear: resp.TotalOperatingIncome3rdYear,
		TotalNetProfit1stYear:       resp.TotalNetProfit1stYear,
		TotalNetProfit2ndYear:       resp.TotalNetProfit2ndYear,
		TotalNetProfit3rdYear:       resp.TotalNetProfit3rdYear,

		// Complex/nested structs
		Occupation:      ConvertOccupation(resp.Occupation),
		CustomerAccount: ConvertCustomerAccounts(resp.CustomerAccount),
		BankAccounts:    ConvertBankAccounts(resp.BankAccounts),
		Correspondences: ConvertCorrespondences(resp.Correspondences),
		Identitys:       ConvertIdentities(resp.Identitys),

		//	helper echannel
		SourceSystemID: resp.SourceSystemID,
	}
}

func ConvertOccupation(src customerresponse.OccupationResponse) customerrequest.OccupationInfo {
	return customerrequest.OccupationInfo{
		OccupationID:           src.OccupationID,
		Position:               src.Position,
		Division:               src.Division,
		ObjectiveID:            src.ObjectiveID,
		SourceIncomeID:         src.SourceIncomeID,
		TotalIncome:            src.TotalIncome,
		ExpensePerMonth:        src.ExpensePerMonth,
		TypeOfBusinessID:       src.TypeOfBusinessID,
		LineOfBusiness:         src.LineOfBusiness,
		InvestmentPurposeID:    src.InvestmentPurposeID,
		ExperienceInProperties: src.ExperienceInProperties,
		ExperienceInSaham:      src.ExperienceInSaham,
		ExperienceInReksadana:  src.ExperienceInReksadana,
		ExperienceInObligasi:   src.ExperienceInObligasi,
		ExperienceInValas:      src.ExperienceInValas,
		ExperienceInDerivatif:  src.ExperienceInDerivatif,
		ExperienceInKomoditi:   src.ExperienceInKomoditi,
	}
}

func ConvertCustomerAccounts(src []customerresponse.CustomerAccountResponse) []customerrequest.CustomerAccountInfo {
	if len(src) == 0 {
		return nil
	}

	out := make([]customerrequest.CustomerAccountInfo, 0, len(src))
	for _, v := range src {
		out = append(out, customerrequest.CustomerAccountInfo{
			ID:                           v.ID,
			AccountTypeID:                v.AccountTypeID,
			RegisterDate:                 v.RegisterDate,
			IsRequest:                    v.IsRequest,
			Remarks:                      v.Remarks,
			SourceRegistrationGovernment: v.SourceRegistrationGovernment,
			SourceRegistrationCorporate:  v.SourceRegistrationCorporate,
			SourceRegistrationMutualFund: v.SourceRegistrationMutualFund,
			IsInvestmentAckMF:            v.IsInvestmentAckMF,
			IsInvestmentAckCorp:          v.IsInvestmentAckCorp,
		})
	}

	return out
}

func ConvertBankAccounts(src []customerresponse.BankAccountResponse) []customerrequest.BankAccountInfo {
	if len(src) == 0 {
		return nil
	}

	out := make([]customerrequest.BankAccountInfo, 0, len(src))
	for _, v := range src {
		out = append(out, customerrequest.BankAccountInfo{
			ID:               v.ID,
			BankID:           v.BankID,
			BankBranchID:     v.BankBranchID,
			AccountNumber:    v.AccountNumber,
			McaAccount:       v.McaAccount,
			AccountName:      v.AccountName,
			AccountType:      v.AccountType,
			Currency:         v.Currency,
			BankBranchName:   v.BankBranchName,
			Branch:           v.Branch,
			JointAccountType: v.JointAccountType,
			Status:           v.Status,
			IsPriority:       v.IsPriority,
			IsCustody:        v.IsCustody,
			IsTaxAmnesty:     v.IsTaxAmnesty,
			IsMCA:            v.IsMCA,
			PaymentSeqCode:   v.PaymentSeqCode,
		})
	}

	return out
}

func ConvertCorrespondences(src []customerresponse.CorrespondenceResponse) []customerrequest.CorrespondenceInfo {
	if len(src) == 0 {
		return nil
	}

	out := make([]customerrequest.CorrespondenceInfo, 0, len(src))
	for _, v := range src {
		out = append(out, customerrequest.CorrespondenceInfo{
			ID:            v.ID,
			Primary:       v.Primary,
			AddressTypeID: v.AddressTypeID,
			Address:       v.Address,
			CountryID:     v.CountryID,
			ProvinceID:    v.ProvinceID,
			PostalCode:    v.PostalCode,
			Phone:         v.Phone,
			MobilePhone1:  v.MobilePhone1,
			MobilePhone2:  v.MobilePhone2,
			FaxNumber:     v.FaxNumber,
			Email:         v.Email,
			StatementType: v.StatementType,
		})
	}

	return out
}

func ConvertIdentities(src []customerresponse.IdentityResponse) []customerrequest.IdentityInfo {
	if len(src) == 0 {
		return nil
	}

	out := make([]customerrequest.IdentityInfo, 0, len(src))
	for _, v := range src {
		out = append(out, customerrequest.IdentityInfo{
			ID:               v.ID,
			IdentityTypeID:   v.IdentityTypeID,
			IdentityTypeName: v.IdentityTypeName,
			IdentityNo:       v.IdentityNo,
			EffectiveDate:    v.EffectiveDate,
			ExpiredDate:      v.ExpiredDate,
			IsLifeTime:       v.IsLifeTime,
			Status:           v.Status,
		})
	}

	return out
}
