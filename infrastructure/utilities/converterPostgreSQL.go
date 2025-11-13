package infrastructureutilities

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	corerepository "E-CustomerAndProfile-Service/core/repository"
	"regexp"
	"strconv"
	"strings"

	"github.com/RumbiaID/pkg-library/app/pkg/constants"
	"github.com/bytesaddict/dancok"
	"github.com/gofiber/fiber/v2"
)

func GenerateQueryInfoPostgreSQL(fiberCtx *fiber.Ctx) corerepository.QueryInfo {
	filter := fiberCtx.Query("filter")
	sort := fiberCtx.Query("sort")
	page := fiberCtx.Query("page")
	pageSize := fiberCtx.Query("pageSize")
	search := fiberCtx.Query("search")

	return ParseQueryInfoPostgreSQL(search, filter, sort, page, pageSize)
}

func ParseQueryInfoPostgreSQL(search string, filter string, sort string, page string, pageSize string) corerepository.QueryInfo {
	if sort == "" {
		sort = "sys_created_time:asc" //"data_status:desc"
	}
	if page == "" {
		page = "1"
	}
	if pageSize == "" {
		pageSize = "20"
	}

	queryInfo := corerepository.QueryInfo{}
	selectParameter := dancok.SelectParameter{}

	pageDescriptor := dancok.PageDescriptor{}
	pi, _ := strconv.ParseInt(page, 10, 32)
	pageDescriptor.PageIndex = int32(pi)
	ps, _ := strconv.ParseInt(pageSize, 10, 32)
	pageDescriptor.PageSize = int32(ps)
	selectParameter.PageDescriptor = pageDescriptor

	sortList := strings.Split(sort, "|")

	for _, sortCriteria := range sortList {
		sortInfo := strings.Split(sortCriteria, ":")

		sortDescriptor := dancok.SortDescriptor{}
		sortDescriptor.FieldName = sortInfo[0]

		if sortDescriptor.FieldName == "data_status" {
			sortDescriptor.FieldName = "sys_row_status"
		}

		if sortInfo[1] == "asc" {
			sortDescriptor.SortDirection = dancok.Ascending
		} else {
			sortDescriptor.SortDirection = dancok.Descending
		}

		selectParameter.SortDescriptors = append(selectParameter.SortDescriptors, sortDescriptor)
	}

	filterList := strings.Split(filter, "|")
	for _, filterCriteria := range filterList {
		if strings.Contains(filterCriteria, ":") {
			filterInfo := strings.Split(filterCriteria, ":")

			filterDescriptor := dancok.FilterDescriptor{}
			filterDescriptor.FieldName = filterInfo[0]

			// to can filter by id or data_status
			if filterDescriptor.FieldName == "id" && filterInfo[2] == "equals" {
				filterDescriptor.Value = DecodeID(filterInfo[1])
			} else if filterDescriptor.FieldName == "data_status" {
				filterDescriptor.FieldName = "sys_row_status"
				filterDescriptor.Value = strconv.Itoa(DataStatusConverter(filterInfo[1]))
			} else {
				filterDescriptor.Value = filterInfo[1]
			}

			switch opt := filterInfo[2]; opt {
			case "equals":
				filterDescriptor.Operator = dancok.IsEqual
			case "notequals":
				filterDescriptor.Operator = dancok.IsNotEqual
			case "greaterthan":
				filterDescriptor.Operator = dancok.IsMoreThan
			case "greaterthanorequal":
				filterDescriptor.Operator = dancok.IsMoreThanOrEqual
			case "lessthan":
				filterDescriptor.Operator = dancok.IsLessThan
			case "lessthanorequal":
				filterDescriptor.Operator = dancok.IsLessThanOrEqual
			case "contains":
				filterDescriptor.Operator = dancok.IsContain
			case "startswith":
				filterDescriptor.Operator = dancok.IsBeginWith
			case "endswith":
				filterDescriptor.Operator = dancok.IsEndWith
			default:
				filterDescriptor.Operator = dancok.IsEqual
			}

			selectParameter.FilterDescriptors = append(selectParameter.FilterDescriptors, filterDescriptor)
		}
	}

	invalidCharsRegex := regexp.MustCompile(`[!@#$%^&*]`)

	// Validate the search parameter
	if !invalidCharsRegex.MatchString(search) {
		queryInfo.Search = search
	}

	queryInfo.SelectParameter = selectParameter
	queryInfo.Filter = filter
	queryInfo.Sort = sort

	return queryInfo
}

func DataStatusConverter(DataStatus string) (SysRowStatus int) {
	switch strings.ToLower(DataStatus) {
	case strings.ToLower(applicationmodel.DATA_STATUS_ACTIVE):
		SysRowStatus = constants.SYSROW_STATUS_ACTIVE
	case strings.ToLower(applicationmodel.DATA_STATUS_PENDING_INSERT):
		SysRowStatus = constants.SYSROW_STATUS_PENDING_INSERT
	case strings.ToLower(applicationmodel.DATA_STATUS_PENDING_UPDATE):
		SysRowStatus = constants.SYSROW_STATUS_PENDING_UPDATE
	case strings.ToLower(applicationmodel.DATA_STATUS_PENDING_DELETE):
		SysRowStatus = constants.SYSROW_STATUS_PENDING_DELETE
	case strings.ToLower(applicationmodel.DATA_STATUS_RETURN_INSERT):
		SysRowStatus = constants.SYSROW_STATUS_RETURN_INSERT
	case strings.ToLower(applicationmodel.DATA_STATUS_RETURN_UPDATE):
		SysRowStatus = constants.SYSROW_STATUS_RETURN_UPDATE
	}

	return SysRowStatus
}
