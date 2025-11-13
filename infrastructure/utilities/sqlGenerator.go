package infrastructureutilities

import (
	"strconv"
	"strings"

	"github.com/bytesaddict/dancok"
)

type SqlGenerator struct {
	TableName           string
	DefaultFieldForSort string
}

func NewSqlGenerator(tableName string, defaultFieldForSort string) *SqlGenerator {
	return &SqlGenerator{tableName, defaultFieldForSort}
}

func (g *SqlGenerator) Generate(param dancok.SelectParameter) string {
	result := "select * from (select ROW_NUMBER() OVER(" + g.ParseSort(param) + ") as RowNumber,* from \"" + g.TableName + "\" " + g.ParseFilter(param) + ") AS T"
	return result
}

func (g *SqlGenerator) Parse(param dancok.SelectParameter) string {
	result := g.ParseFilter(param) + g.ParseSort(param)
	return result
}

func (g *SqlGenerator) ParseFilter(param dancok.SelectParameter) string {
	filterText := ""
	if len(param.FilterDescriptors) > 0 {
		filterText = " WHERE "
		isFirstFilter := true
		for _, filter := range param.FilterDescriptors {
			if isFirstFilter {
				filterText += filter.FieldName
				isFirstFilter = false
			} else {
				filterText += " AND " + filter.FieldName
			}

			value := g.TransformFieldValueIfNeeded(filter.FieldName, filter.Value.(string))

			switch opt := filter.Operator; opt {
			case dancok.IsEqual:
				filterText += " = '" + value + "'"
			case dancok.IsNotEqual:
				filterText += " != '" + value + "'"
			case dancok.IsLessThan:
				filterText += " < '" + value + "'"
			case dancok.IsLessThanOrEqual:
				filterText += " <= '" + value + "'"
			case dancok.IsMoreThan:
				filterText += " > '" + value + "'"
			case dancok.IsMoreThanOrEqual:
				filterText += " >= '" + value + "'"
			case dancok.IsContain:
				filterText += " ILIKE '%" + value + "%'"
			case dancok.IsBeginWith:
				filterText += " ILIKE '" + value + "%'"
			case dancok.IsEndWith:
				filterText += " ILIKE '%" + value + "'"
			case dancok.IsBetween:
				filterText += " BETWEEN '" + value + "' AND '" + g.TransformFieldValueIfNeeded(filter.FieldName, filter.Value2.(string)) + "'"
			case dancok.IsIn:
				filterText += " IN (" + ParseRangeValues(filter.RangeValues, g, filter.FieldName) + ")"
			case dancok.IsNotIn:
				filterText += " NOT IN (" + ParseRangeValues(filter.RangeValues, g, filter.FieldName) + ")"
			}
		}
	}

	if len(param.CompositeFilterDescriptors) > 0 {
		isFirstCompositeFilter := true
		for _, filter := range param.CompositeFilterDescriptors {
			if isFirstCompositeFilter {
				if filterText == "" {
					filterText = " WHERE ("
				} else {
					filterText += " " + string(filter.Condition) + " ("
				}
				isFirstCompositeFilter = false
			} else {
				filterText += " AND ("
			}

			isFirstItem := true
			for _, item := range filter.GroupFilterDescriptor.Items {
				value := g.TransformFieldValueIfNeeded(item.FieldName, item.Value.(string))
				if isFirstItem {
					switch opt := item.Operator; opt {
					case dancok.IsEqual:
						filterText += item.FieldName + " = '" + value + "'"
					case dancok.IsNotEqual:
						filterText += item.FieldName + " != '" + value + "'"
					case dancok.IsLessThan:
						filterText += item.FieldName + " < " + value
					case dancok.IsLessThanOrEqual:
						filterText += item.FieldName + " <= " + value
					case dancok.IsMoreThan:
						filterText += item.FieldName + " > " + value
					case dancok.IsMoreThanOrEqual:
						filterText += item.FieldName + " >= " + value
					}
					isFirstItem = false
				} else {
					switch opt := item.Operator; opt {
					case dancok.IsEqual:
						filterText += " " + string(filter.GroupFilterDescriptor.Condition) + " " + item.FieldName + " = '" + value + "'"
					case dancok.IsNotEqual:
						filterText += " " + string(filter.GroupFilterDescriptor.Condition) + " " + item.FieldName + " != '" + value + "'"
					case dancok.IsLessThan:
						filterText += " " + string(filter.GroupFilterDescriptor.Condition) + " " + item.FieldName + " < " + value
					case dancok.IsLessThanOrEqual:
						filterText += " " + string(filter.GroupFilterDescriptor.Condition) + " " + item.FieldName + " <= " + value
					case dancok.IsMoreThan:
						filterText += " " + string(filter.GroupFilterDescriptor.Condition) + " " + item.FieldName + " > " + value
					case dancok.IsMoreThanOrEqual:
						filterText += " " + string(filter.GroupFilterDescriptor.Condition) + " " + item.FieldName + " >= " + value
					}
				}
			}

			filterText += ")"
		}
	}

	return filterText
}

func (g *SqlGenerator) ParseSort(param dancok.SelectParameter) string {
	sortText := " "

	if len(param.SortDescriptors) > 0 {
		isFirstSort := true
		sortText += "order by"
		for _, sort := range param.SortDescriptors {
			if isFirstSort {
				sortText += " " + sort.FieldName
				isFirstSort = false
			} else {
				sortText += "," + sort.FieldName
			}

			if sort.SortDirection == dancok.Ascending {
				sortText += " asc"
			} else {
				sortText += " desc"
			}
		}
	} else {
		sortText += " order by " + g.DefaultFieldForSort + " desc"
	}

	return sortText
}

func ParseRangeValues(values []any, g *SqlGenerator, fieldName string) string {
	valueText := ""
	if len(values) > 0 {
		isFirstValue := true
		_, isStringType := values[0].(string)
		if isStringType {
			for _, v := range values {
				value := g.TransformFieldValueIfNeeded(fieldName, v.(string))
				if isFirstValue {
					valueText = "'" + value + "'"
					isFirstValue = false
				} else {
					valueText += ",'" + value + "'"
				}
			}
		} else {
			for _, v := range values {
				if isFirstValue {
					valueText = strconv.Itoa(v.(int))
					isFirstValue = false
				} else {
					valueText += "," + strconv.Itoa(v.(int))
				}
			}
		}
	}
	return valueText
}

func (g *SqlGenerator) TransformFieldValue(value string) string {
	return strings.ReplaceAll(value, "_", " ")
}

func (g *SqlGenerator) TransformFieldValueIfNeeded(fieldName, value string) string {
	if fieldName == "tenant_code" || fieldName == "id" || fieldName == "table_name" {
		return value
	}

	return g.TransformFieldValue(value)
}
