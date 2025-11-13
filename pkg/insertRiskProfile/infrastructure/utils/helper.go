package utils

import (
	customerresponse "E-CustomerAndProfile-Service/pkg/customer/application/customerresponse"
	"strings"
)

func ToUpperCase(str string) string {
	return strings.ToUpper(str)
}

func ConvertToCustomerResponse(corebankResponse customerresponse.CIFInfo) customerresponse.CustomerResponse {

	result := customerresponse.CustomerResponse{}

	result.CIF = corebankResponse.CIF
	result.InvestorType = corebankResponse.InvestorType
	result.MotherMaidenName = corebankResponse.MotherMaidenName
	result.FullName = corebankResponse.FullName
	result.NickName = corebankResponse.NickName
	result.TitleBeforeNameID = corebankResponse.TitleBeforeNameID
	result.TitleAfterNameID = corebankResponse.TitleAfterNameID
	result.PlaceOfBirth = corebankResponse.PlaceOfBirthID
	result.DateOfBirth = corebankResponse.DateOfBirth
	result.Gender = corebankResponse.Gender
	result.NumberOfDependent = corebankResponse.NumberOfDependent
	result.LastEducation = corebankResponse.LastEducation
	result.MaritalStatusID = corebankResponse.MaritalStatusID
	result.NationalityID = corebankResponse.NationalityID
	result.ReligionID = corebankResponse.ReligionID
	result.SegmentID = corebankResponse.SegmentID
	result.Occupation.OccupationID = corebankResponse.Occupation
	result.Occupation.MainIncomePerYearID = corebankResponse.MainIncomePerYearID

	result.DeedOfEstablishmentNumber = corebankResponse.DeedOfEstablishment
	result.DateOfEstablishment = corebankResponse.DateOfEstablishment
	result.PlaceOfEstablishmentID = corebankResponse.PlaceOfEstablishmentID
	result.CompanyCharacteristicID = corebankResponse.CharacteristicID
	result.DomicileID = corebankResponse.DomicileID
	result.Occupation.TypeOfBusinessID = corebankResponse.TypeOfBusinessID
	result.Occupation.LineOfBusiness = corebankResponse.LineOfBusiness
	result.Status = corebankResponse.Status

	for _, t := range corebankResponse.BankAccounts {
		bankAccount := customerresponse.BankAccountResponse{}
		bankAccount.AccountName = t.AccountName
		bankAccount.AccountNumber = t.AccountNumber
		bankAccount.AccountType = t.AccountType
		bankAccount.AccountTypeName = t.AccountTypeName
		bankAccount.BankBranchID = t.BankBranchID
		bankAccount.BankID = t.BankID
		bankAccount.BankName = t.BankName
		bankAccount.Branch = t.Branch
		bankAccount.Currency = t.Currency
		bankAccount.CurrencyName = t.CurrencyName
		bankAccount.IsCustody = t.IsCustody
		bankAccount.IsPriority = t.IsPriority
		bankAccount.IsTaxAmnesty = t.IsTaxAmnesty
		bankAccount.JointAccountType = t.JointAccountType
		bankAccount.IsMCA = t.IsMCA
		bankAccount.Status = normalizeStatus(t.Status)

		result.BankAccounts = append(result.BankAccounts, bankAccount)
	}

	for _, t := range corebankResponse.CustomerAddress {
		correspondence := customerresponse.CorrespondenceResponse{}

		correspondence.Primary = t.Primary
		correspondence.AddressTypeID = t.AddressTypeID
		correspondence.Address = t.Address
		correspondence.CountryID = t.CountryID
		correspondence.ProvinceID = t.ProvinceID
		correspondence.PostalCode = t.PostalCode
		correspondence.Phone = t.Phone
		correspondence.FaxNumber = t.FaxNumber
		correspondence.Email = t.Email

		result.Correspondences = append(result.Correspondences, correspondence)
	}

	for _, t := range corebankResponse.Identity {
		id := customerresponse.IdentityResponse{}

		id.IdentityTypeID = t.IdentityTypeID
		id.IdentityNo = t.IdentityNo
		id.EffectiveDate = t.EffectiveDate
		id.ExpiredDate = t.ExpiredDate
		id.IsLifeTime = t.IsLifeTime
		id.Status = t.Status

		result.Identitys = append(result.Identitys, id)
	}

	return result
}

func normalizeStatus(s string) string {
	up := strings.ToUpper(strings.TrimSpace(s))
	switch up {
	case "ACTIVE":
		return "Active"
	case "INACTIVE":
		return "Inactive"
	default:
		return s
	}
}
