package corerepository

import "github.com/bytesaddict/dancok"

type QueryInfo struct {
	Search          string
	Filter          string
	Sort            string
	SelectParameter dancok.SelectParameter
}
