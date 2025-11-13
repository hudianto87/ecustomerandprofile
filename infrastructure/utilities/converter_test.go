package infrastructureutilities

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseQueryInfo(t *testing.T) {
	// Define a structure for specifying input and output data  of a single test case
	tests := []struct {
		testcode int
		filter   string
		sort     string
	}{
		// First test case
		{
			testcode: 1,
			filter:   "",
			sort:     "",
		},
		{
			testcode: 2,
			filter:   "referencegroupname:a:equals",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 3,
			filter:   "referencegroupname:a:equals",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 4,
			filter:   "referencegroupname:a:contains",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 5,
			filter:   "referencegroupname:a:contains",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 6,
			filter:   "referencegroupname:a:startswith",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 7,
			filter:   "referencegroupname:a:startswith",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 8,
			filter:   "referencegroupname:a:endswith",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 9,
			filter:   "referencegroupname:a:endswith",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 10,
			filter:   "referencegroupname:a:greaterthan",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 11,
			filter:   "referencegroupname:a:greaterthan",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 12,
			filter:   "referencegroupname:a:greaterthanorequal",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 13,
			filter:   "referencegroupname:a:greaterthanorequal",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 14,
			filter:   "referencegroupname:a:lessthan",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 15,
			filter:   "referencegroupname:a:lessthan",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 16,
			filter:   "referencegroupname:a:lessthanorequal",
			sort:     "referencegroupname:asc",
		},
		{
			testcode: 17,
			filter:   "referencegroupname:a:lessthanorequal",
			sort:     "referencegroupname:desc",
		},
		{
			testcode: 18,
			filter:   "referencegroupname:a:notequals",
			sort:     "referencegroupname:asc",
		},
	}

	for _, test := range tests {
		filter := test.filter
		sort := test.sort
		page := "1"
		pageSize := "20"

		queryInfo := ParseQueryInfo(filter, sort, page, pageSize)
		//Validate Data
		assert.GreaterOrEqual(t, 1, len(queryInfo.SelectParameter.FilterDescriptors), "FilterDescriptors does not match")
		assert.GreaterOrEqual(t, 1, len(queryInfo.SelectParameter.SortDescriptors), "SortDescriptors does not match")
	}

	filter := "referencegroupname:a:xxxxx"
	sort := ""
	page := ""
	pageSize := ""

	queryInfo := ParseQueryInfo(filter, sort, page, pageSize)
	//Validate Data
	assert.GreaterOrEqual(t, 1, len(queryInfo.SelectParameter.FilterDescriptors), "FilterDescriptors does not match")
	assert.GreaterOrEqual(t, 1, len(queryInfo.SelectParameter.SortDescriptors), "SortDescriptors does not match")
}
