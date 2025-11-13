package applicationexception

import (
	applicationresponse "E-CustomerAndProfile-Service/application/response"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

var ErrDataNotFound = errors.New("data not found")

func GenerateErrorStruct(correlationId string, err string, tin time.Time, data *string) applicationresponse.ApiResponseBase[string] {
	response := applicationresponse.ApiResponseBase[string]{}
	response.CorrelationID = correlationId
	response.Success = false
	response.Error = err
	response.Tin = tin
	response.Tout = time.Now()
	response.Data = data

	return response
}

func GenerateErrorResponse(fiberCtx *fiber.Ctx, correlationId string, err string, tin time.Time, data *string, code int) error {
	response := applicationresponse.ApiResponseBase[string]{}
	response.CorrelationID = correlationId
	response.Success = false
	response.Error = err
	response.Tin = tin
	response.Tout = time.Now()
	response.Data = data

	return fiberCtx.Status(code).JSON(&response)
}

func GenerateErrorResponseWithData[T any](fiberCtx *fiber.Ctx, correlationId string, err string, tin time.Time, data *T, code int) error {
	response := applicationresponse.ApiResponseBase[T]{}
	response.CorrelationID = correlationId
	response.Success = false
	response.Error = err
	response.Tin = tin
	response.Tout = time.Now()
	response.Data = data

	return fiberCtx.Status(code).JSON(&response)
}

var codePattern = regexp.MustCompile(`^\d{4}\|`)

func FormatError(err string) error {
	if codePattern.MatchString(err) {
		return fmt.Errorf("%s", err)
	}
	return GetErrorMessage("999X", map[string]string{"message": err})
}

type code string

const (
	CODE_0101 code = "0101"
	CODE_0201 code = "0201"
	CODE_0202 code = "0202"
	CODE_0203 code = "0203"
	CODE_0901 code = "0901"
	CODE_0902 code = "0902"
	CODE_0903 code = "0903"
	CODE_0904 code = "0904"
	CODE_0905 code = "0905"
	CODE_0906 code = "0906"
	CODE_0907 code = "0907"
	CODE_0908 code = "0908"
	CODE_0909 code = "0909"
	CODE_0910 code = "0910"
	CODE_0911 code = "0911"
	CODE_0912 code = "0912"
	CODE_0913 code = "0913"
	CODE_0914 code = "0914"
	CODE_0915 code = "0915"
	CODE_0916 code = "0916"
	CODE_0917 code = "0917"
	CODE_0918 code = "0918"
	CODE_0919 code = "0919"
	CODE_0920 code = "0920"
	CODE_0921 code = "0921"
	CODE_0922 code = "0922"
	CODE_0923 code = "0923"
	CODE_0924 code = "0924"
	CODE_0925 code = "0925"
	CODE_0926 code = "0926"
	CODE_0927 code = "0927"
	CODE_0928 code = "0928"
	CODE_0929 code = "0929"
	CODE_0930 code = "0930"
	CODE_0931 code = "0931"
	CODE_0932 code = "0932"
	CODE_0933 code = "0933"
	CODE_0934 code = "0934"
	CODE_0935 code = "0935"
	CODE_0936 code = "0936"
	CODE_0937 code = "0937"
	CODE_0938 code = "0938"
	CODE_0939 code = "0939"
	CODE_0940 code = "0940"
	CODE_0941 code = "0941"
	CODE_0942 code = "0942"
	CODE_0943 code = "0943"
	CODE_0944 code = "0944"
	CODE_0945 code = "0945"
	CODE_0946 code = "0946"
	CODE_0947 code = "0947"
	CODE_0948 code = "0948"
	CODE_0949 code = "0949"
	CODE_0950 code = "0950"
	CODE_0951 code = "0951"
	CODE_0952 code = "0952"
	CODE_0953 code = "0953"
	CODE_0954 code = "0954"
	CODE_0955 code = "0955"
	CODE_0956 code = "0956"
	CODE_0957 code = "0957"
	CODE_0958 code = "0958"
	CODE_0959 code = "0959"
	CODE_0960 code = "0960"
	CODE_0961 code = "0961"
	CODE_0962 code = "0962"
	CODE_0963 code = "0963"
	CODE_0964 code = "0964"
	CODE_0965 code = "0965"
	CODE_0966 code = "0966"
	CODE_0967 code = "0967"
	CODE_0968 code = "0968"
	CODE_0969 code = "0969"
	CODE_0970 code = "0970"
	CODE_0971 code = "0971"
	CODE_0972 code = "0972"
	CODE_0973 code = "0973"
	CODE_0974 code = "0974"
	CODE_0975 code = "0975"
	CODE_0976 code = "0976"
	CODE_0977 code = "0977"
	CODE_0978 code = "0978"
	CODE_0979 code = "0979"
	CODE_0980 code = "0980"
	CODE_0981 code = "0981"
	CODE_0982 code = "0982"
	CODE_0983 code = "0983"
	CODE_0984 code = "0984"
	CODE_0985 code = "0985"
	CODE_0986 code = "0986"
	CODE_999X code = "999X"
)

var ErrorCode = map[code]string{
	CODE_0101: "Risk Profile has been expired, please renew your Risk Profile.",
	CODE_0201: "Minimum balance after redemption is too low. Please reduce the amount or choose Redeem All.",
	CODE_0202: "Minimum balance after switching is too low. Please reduce the amount or select all units to switch.",
	CODE_0203: "Balance after Redeem All is running out.",
	CODE_0901: "AddRecordFail",
	CODE_0902: "Agent CIMB Clicks not found.",
	CODE_0903: "Customer already exists.",
	CODE_0904: "Customer Bank Account and/or Product Bank Account is null.",
	CODE_0905: "Customer Bank Account not found.",
	CODE_0906: "Customer not found.",
	CODE_0907: "Investment Account {InvAccountNo} not found.",
	CODE_0908: "Investment Account {InvAccountNo} parameter is null.",
	CODE_0909: "Product {ProductName} has no program CRISP or CRISP Plus.",
	CODE_0910: "Product Bank Account not found. Product {ProductCode}.",
	CODE_0911: "Product Currency does not match with Customer Bank Account Currency.",
	CODE_0912: "Product not found.",
	CODE_0913: "Product Switching In not found. Product {productCodeTo}.",
	CODE_0914: "Risk Profile Not Exist.",
	CODE_0915: "Product Type CRISP or Protected Fund are not allowed for this transaction.",
	CODE_0916: "Program not found. Available Program Code: CRISP, CRISPPLUS.",
	CODE_0917: "Transaction can't cross currency.",
	CODE_0918: "Transaction not found.",
	CODE_0919: "UpdateRecordFail.",
	CODE_0920: "Cannot make transactions with this product from CLICKS.",
	CODE_0921: "Cannot make transactions with Tax Amnesty Account from CLICKS.",
	CODE_0922: "ProgramCode is null or not implemented.",
	CODE_0923: "Insufficient Quota.",
	CODE_0924: "KITAS / Passport is already expired.",
	CODE_0925: "Price for today not exist.",
	CODE_0926: "Coupon frequency for the product not exist.",
	CODE_0927: "Base for the product not exist.",
	CODE_0928: "Next coupon not exist for the product.",
	CODE_0929: "Coupon rate not exist for the product.",
	CODE_0930: "Face value less than minimal unit SELL.",
	CODE_0931: "Face value less than minimal amount BUY.",
	CODE_0932: "Face value more than maximum amount BUY.",
	CODE_0933: "Face value = 0 (in BUY).",
	CODE_0934: "Face value = 0 (in SELL).",
	CODE_0935: "Units to sell more than available outstanding units.",
	CODE_0936: "Buy transaction not found.",
	CODE_0937: "Data transaction buy not found for sell process.",
	CODE_0938: "ID Buy Transaction empty for sell process.",
	CODE_0939: "Face value not equal to product multiple.",
	CODE_0940: "Quota has been freezed.",
	CODE_0941: "Customer cannot open an investment account, please contact the nearest branch.",
	CODE_0942: "Customer has been registered in AML watchlist.",
	CODE_0943: "SID Corp is dormant or empty.",
	CODE_0944: "Customer Risk Profile not allowed for corporate product transaction.",
	CODE_0945: "Customer Risk Profile not allowed for government product transaction.",
	CODE_0946: "Customer risk profile is lower than product risk profile.",
	CODE_0947: "Province, city, occupation not found (SBN).",
	CODE_0948: "Province, city not found (SBN).",
	CODE_0949: "Province not found (SBN).",
	CODE_0950: "City not found (SBN).",
	CODE_0951: "Occupation not found (SBN).",
	CODE_0952: "Other mandatory field not found (SBN).",
	CODE_0953: "Product Fund House does not match with ProductTo Fund House.",
	CODE_0954: "Amount less than minimum Top Up.",
	CODE_0955: "Amount less than minimum subscription.",
	CODE_0956: "CP Tier Code {CPTierCode} not found. Product {ProductCode}.",
	CODE_0957: "Product {productCode} or ProductTo {productCodeTo} are not allowed for this transaction.",
	CODE_0958: "SID MF is Blocked.",
	CODE_0959: "Product fee not found, [Product Code = {productCode}].",
	CODE_0960: "Product installment fee not found, [Product Code = {productCode}].",
	CODE_0961: "Statement type not found in config.",
	CODE_0962: "Sales CIMB {channelID} not found.",
	CODE_0963: "Sales CIMB {channelID} has resigned.",
	CODE_0964: "Sales CIMB {channelID} not registered at sales level.",
	CODE_0965: "Product configuration not found.",
	CODE_0966: "Product spread not found.",
	CODE_0967: "Selected account not valid.",
	CODE_0968: "Sales Code cannot be empty.",
	CODE_0969: "Sales Code not valid.",
	CODE_0970: "BUY Transaction not valid for CRM.",
	CODE_0971: "Only SWT & RED are valid for CRM.",
	CODE_0972: "ID Fee Transaction Not Found.",
	CODE_0973: "Channel Not Found.",
	CODE_0974: "Transaction Fee Not Found.",
	CODE_0975: "Price exceed minimum spread.",
	CODE_0976: "Price exceed maximum spread.",
	CODE_0977: "User ID sales empty.",
	CODE_0978: "User ID BM empty.",
	CODE_0979: "Fee less than minimum product fee or more than maximum product fee.",
	CODE_0980: "Flag Resiko Investasi Tidak Boleh Kosong.",
	CODE_0981: "Customer in case pending approve.",
	CODE_0982: "Program CRISP or CRISP Plus is inactive for Product {ProductName}.",
	CODE_0983: "Product Category Not Valid.",
	CODE_0984: "Expired Date KITAS / Passport is null.",
	CODE_0985: "Invalid Reference. {message}",
	CODE_0986: "Invalid Date Format. {message}",
	CODE_999X: "Unhandled Exception. {message}",
}

// GetErrorMessage return string "code|message" with replacable placeholder.
// sample of placeholder: {InvAccountNo}
// usage: GetErrorMessage("0907", map[string]string{"InvAccountNo": "12345"})
func GetErrorMessage(errorCode code, params map[string]string) error {
	msg, ok := ErrorCode[errorCode]
	if !ok {
		return fmt.Errorf("%s|Unknown error code", errorCode)
	}

	// chane placeholder
	for key, val := range params {
		placeholder := fmt.Sprintf("{%s}", key)
		msg = strings.ReplaceAll(msg, placeholder, val)
	}

	return fmt.Errorf("%s|%s", errorCode, msg)
}
