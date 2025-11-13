package v2marketinginfrastructureutilities

import (
	infrastructureutilities "E-CustomerAndProfile-Service/infrastructure/utilities"
	v2marketingapplicationresponse "E-CustomerAndProfile-Service/pkg/marketing/application/response"
	v2marketingcoreentities "E-CustomerAndProfile-Service/pkg/marketing/core/entities"
)

func ConvertToMarketing(entity v2marketingapplicationresponse.MarketingResponse) v2marketingcoreentities.Marketing {
	result := v2marketingcoreentities.Marketing{}

	result.ID = infrastructureutilities.DecodeID(entity.ID)
	result.Name = entity.Name
	result.LevelID = entity.LevelID
	result.NIK = entity.NIK
	result.User = entity.User
	result.UserID = entity.UserID
	result.Code = entity.Code
	result.SexID = entity.SexID
	result.BirthOfDate = entity.BirthOfDate
	result.MaritalStatusID = entity.MaritalStatusID
	result.NationalityID = entity.NationalityID
	result.MarketingTypeID = entity.MarketingTypeID
	result.OccupationID = entity.OccupationID
	result.TaxNumber = entity.TaxNumber
	result.MothersMaidenName = entity.MothersMaidenName
	result.Beneficiary = entity.Beneficiary
	result.OfficeCode = entity.OfficeCode
	result.TaxCategory = entity.TaxCategory
	result.IDType = entity.IDType
	result.IDNumber = entity.IDNumber
	result.ExternalCode = entity.ExternalCode
	result.IDIssuedDate = entity.IDIssuedDate
	result.IDExpiredDate = entity.IDExpiredDate
	result.Status = entity.Status
	result.EffectiveDate = entity.EffectiveDate
	result.Location = entity.Location
	result.LocationCode = entity.LocationCode
	result.JobTitle = entity.JobTitle
	result.LocationBancas = entity.LocationBancas
	result.LocationCodeBancas = entity.LocationCodeBancas
	result.IsPPJ = entity.IsPPJ
	result.IsUpdateStructure = entity.IsUpdateStructure
	result.ParentID = infrastructureutilities.DecodeID(entity.ParentID)
	result.MoveMarketing = infrastructureutilities.DecodeID(entity.MoveMarketing)
	result.IsPreferred = entity.IsPreferred
	result.IsRegular = entity.IsRegular
	result.IsPrivate = entity.IsPrivate
	result.BiCode = entity.BiCode
	result.InactiveDate = entity.InactiveDate
	result.SprintCode = entity.SprintCode

	return result
}

func ConvertToMarketingReadList(list []v2marketingapplicationresponse.MarketingResponse) []v2marketingcoreentities.MarketingRead {
	modelList := []v2marketingcoreentities.MarketingRead{}

	for _, e := range list {
		model := v2marketingcoreentities.MarketingRead{}

		model.ID = e.ID
		model.Name = e.Name
		model.NIK = e.NIK
		model.Level = e.LevelID
		model.User = e.User
		model.UserID = e.UserID
		model.Code = e.Code
		model.Status = e.Status
		model.EffectiveDate = e.EffectiveDate
		model.Location = e.Location
		model.LocationCode = e.LocationCode
		model.JobTitle = e.JobTitle
		model.LocationBancas = e.LocationBancas
		model.LocationCodeBancas = e.LocationCodeBancas
		model.IsPPJ = e.IsPPJ
		model.ParentID = e.ParentID

		modelList = append(modelList, model)
	}

	return modelList
}
