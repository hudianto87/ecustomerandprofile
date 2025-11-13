package infrastructureutilities

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"strconv"
	"testing"

	"github.com/speps/go-hashids/v2"
	"github.com/stretchr/testify/assert"
)

var RESULT_HASHID string
var ORIGINAL_ID int64 = 1234

func TestEncodeID(t *testing.T) {
	id := int64(ORIGINAL_ID)
	ids := strconv.FormatInt(id, 10)
	var arrs = []string{ids}
	var arri = []int{}

	for _, i := range arrs {
		j, _ := strconv.Atoi(i)

		arri = append(arri, j)
	}

	hd := hashids.NewData()
	hd.Salt = infrastructureconfiguration.HashSalt
	h, _ := hashids.NewWithData(hd)
	hashid, _ := h.Encode(arri)

	result := EncodeID(id)

	RESULT_HASHID = result

	assert.Equalf(t, hashid, result, "Hashid does not match")
}

func TestDecodeID(t *testing.T) {

	result := DecodeID(RESULT_HASHID)

	assert.Equalf(t, ORIGINAL_ID, result, "ID does not match")
}
