package infrastructureutilities

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	corerepository "E-CustomerAndProfile-Service/core/repository"
	"strconv"
	"strings"

	"github.com/RumbiaID/pkg-library/app/pkg/constants"
	"github.com/bytesaddict/dancok"
	"github.com/gofiber/fiber/v2"
)

func GenerateQueryInfo(fiberCtx *fiber.Ctx) corerepository.QueryInfo {
	filter := fiberCtx.Query("filter")
	sort := fiberCtx.Query("sort")
	page := fiberCtx.Query("page")
	pageSize := fiberCtx.Query("pageSize")

	return ParseQueryInfo(filter, sort, page, pageSize)
}
func ParseQueryInfo(filter string, sort string, page string, pageSize string) corerepository.QueryInfo {

	if sort == "" {
		sort = "default:asc" //"data_status:desc"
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
	//fmt.Println("sortList : ", sortList)
	for _, sortCriteria := range sortList {
		sortInfo := strings.Split(sortCriteria, ":")

		sortDescriptor := dancok.SortDescriptor{}
		sortDescriptor.FieldName = sortInfo[0]
		if sortInfo[1] == "asc" {
			sortDescriptor.SortDirection = dancok.Ascending
		} else {
			sortDescriptor.SortDirection = dancok.Descending
		}

		selectParameter.SortDescriptors = append(selectParameter.SortDescriptors, sortDescriptor)
	}

	filterList := strings.Split(filter, "|")
	//fmt.Println("filterList : ", filterList)
	for _, filterCriteria := range filterList {
		if strings.Contains(filterCriteria, ":") {
			filterInfo := strings.Split(filterCriteria, ":")

			filterDescriptor := dancok.FilterDescriptor{}
			filterDescriptor.FieldName = strings.Replace(filterInfo[0], "_", "", -1)

			// to can filter by id
			if filterDescriptor.FieldName == "id" && filterInfo[2] == "equals" {
				filterDescriptor.Value = DecodeID(filterInfo[1])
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
	queryInfo.SelectParameter = selectParameter
	queryInfo.Filter = filter
	queryInfo.Sort = sort

	return queryInfo
}

func RowStatusConverter(RowStatus int) (status string) {
	if RowStatus == constants.SYSROW_STATUS_PENDING_INSERT {
		status = applicationmodel.DATA_STATUS_PENDING_INSERT
	} else if RowStatus == constants.SYSROW_STATUS_PENDING_UPDATE {
		status = applicationmodel.DATA_STATUS_PENDING_UPDATE
	} else if RowStatus == constants.SYSROW_STATUS_PENDING_DELETE {
		status = applicationmodel.DATA_STATUS_PENDING_DELETE
	} else if RowStatus == constants.SYSROW_STATUS_RETURN_INSERT {
		status = applicationmodel.DATA_STATUS_RETURN_INSERT
	} else if RowStatus == constants.SYSROW_STATUS_RETURN_UPDATE {
		status = applicationmodel.DATA_STATUS_RETURN_UPDATE
	} else if RowStatus == constants.SYSROW_STATUS_ACTIVE {
		status = applicationmodel.DATA_STATUS_ACTIVE
	}

	return status
}
