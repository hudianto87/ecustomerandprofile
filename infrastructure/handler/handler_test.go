package handler

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestHealthNormal(t *testing.T) {
	//mockRedisPinger := infrastructurepingermocks.NewIPinger(t)
	//mockRedisPinger.Wg.Add(1)
	//mockRedisPinger.EXPECT().Ping(mock.Anything).Return(nil)

	// mockCommandMongoPinger := infrastructurepingermocks.NewIPinger(t)
	// mockCommandMongoPinger.Wg.Add(1)
	// mockCommandMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)

	// mockQueryMongoPinger := infrastructurepingermocks.NewIPinger(t)
	// mockQueryMongoPinger.Wg.Add(1)
	// mockQueryMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)

	// mockRejectMongoPinger := infrastructurepingermocks.NewIPinger(t)
	// mockRejectMongoPinger.Wg.Add(1)
	// mockRejectMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)

	//mockKafkaPinger := infrastructurepingermocks.NewIPinger(t)
	//mockKafkaPinger.Wg.Add(1)
	//mockKafkaPinger.EXPECT().Ping(mock.Anything).Return(nil)

	handler := NewHandler()
	fiberApp := fiber.New()
	fiberApp.Get("/health/liveness", handler.Liveness)
	fiberApp.Get("/health/readiness", handler.Readiness)

	// Define a structure for specifying input and output data  of a single test case
	tests := []struct {
		testcode     int
		data         []byte
		description  string // description of the test case
		verb         string // http verb
		route        string // route path to test
		expectedCode int    // expected HTTP status code
	}{
		//First test case
		{
			testcode:     1,
			data:         []byte(""),
			description:  "Liveness",
			verb:         "GET",
			route:        "/health/liveness",
			expectedCode: 200,
		},
		{
			testcode:     2,
			data:         []byte(""),
			description:  "Readiness",
			verb:         "GET",
			route:        "/health/readiness",
			expectedCode: 200,
		},
	}

	// Iterate through test single test cases
	for _, test := range tests {

		// Create a new http request with the route from the test case
		req := httptest.NewRequest(test.verb, test.route, bytes.NewBuffer(test.data))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Add("X-SSO-TenantCode", "T9999")
		req.Header.Add("X-SSO-UserName", "UnitTest")
		req.Header.Add("X-Real-IP", "127.0.0.1")
		req.Header.Add("X-CORRELATION-ID", "12300000-0000-0000-0000-000000010001")

		// Perform the request plain with the app,
		// the second argument is a request latency
		// (set to -1 for no latency)
		resp, _ := fiberApp.Test(req, -1)

		defer resp.Body.Close()

		// Verify, if the status code is as expected
		assert.Equalf(t, test.expectedCode, resp.StatusCode, test.description)
	}
}

//func TestHealthRedisFailed(t *testing.T) {
//	mockRedisPinger := infrastructurepingermocks.NewIPinger(t)
//	mockRedisPinger.Wg.Add(1)
//	mockRedisPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	// mockCommandMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockCommandMongoPinger.Wg.Add(1)
//	// mockCommandMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockQueryMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockQueryMongoPinger.Wg.Add(1)
//	// mockQueryMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockRejectMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockRejectMongoPinger.Wg.Add(1)
//	// mockRejectMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	mockKafkaPinger := infrastructurepingermocks.NewIPinger(t)
//	mockKafkaPinger.Wg.Add(1)
//	mockKafkaPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	handler := NewHandler(mockRedisPinger, mockKafkaPinger)
//	fiberApp := fiber.New()
//	fiberApp.Get("/health/liveness", handler.Liveness)
//	fiberApp.Get("/health/readiness", handler.Readiness)
//
//	// Define a structure for specifying input and output data  of a single test case
//	tests := []struct {
//		testcode     int
//		data         []byte
//		description  string // description of the test case
//		verb         string // http verb
//		route        string // route path to test
//		expectedCode int    // expected HTTP status code
//	}{
//		// First test case
//		{
//			testcode:     1,
//			data:         []byte(""),
//			description:  "Liveness",
//			verb:         "GET",
//			route:        "/health/liveness",
//			expectedCode: 200,
//		},
//		{
//			testcode:     2,
//			data:         []byte(""),
//			description:  "Readiness",
//			verb:         "GET",
//			route:        "/health/readiness",
//			expectedCode: 422,
//		},
//	}
//
//	// Iterate through test single test cases
//	for _, test := range tests {
//
//		// Create a new http request with the route from the test case
//		req := httptest.NewRequest(test.verb, test.route, bytes.NewBuffer(test.data))
//		req.Header.Set("Content-Type", "application/json")
//		req.Header.Add("X-SSO-TenantCode", "T9999")
//		req.Header.Add("X-SSO-UserName", "UnitTest")
//		req.Header.Add("X-Real-IP", "127.0.0.1")
//		req.Header.Add("X-CORRELATION-ID", "12300000-0000-0000-0000-000000010001")
//
//		// Perform the request plain with the app,
//		// the second argument is a request latency
//		// (set to -1 for no latency)
//		resp, _ := fiberApp.Test(req, -1)
//
//		if test.testcode == 2 {
//			mockRedisPinger.Wg.Wait()
//			// mockCommandMongoPinger.Wg.Wait()
//			// mockQueryMongoPinger.Wg.Wait()
//			// mockRejectMongoPinger.Wg.Wait()
//			mockKafkaPinger.Wg.Wait()
//		}
//
//		defer resp.Body.Close()
//
//		// Verify, if the status code is as expected
//		assert.Equalf(t, test.expectedCode, resp.StatusCode, test.description)
//	}
//}
//
//func TestHealthCommandMongoFailed(t *testing.T) {
//	mockRedisPinger := infrastructurepingermocks.NewIPinger(t)
//	mockRedisPinger.Wg.Add(1)
//	mockRedisPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockCommandMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockCommandMongoPinger.Wg.Add(1)
//	// mockCommandMongoPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	// mockQueryMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockQueryMongoPinger.Wg.Add(1)
//	// mockQueryMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockRejectMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockRejectMongoPinger.Wg.Add(1)
//	// mockRejectMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	mockKafkaPinger := infrastructurepingermocks.NewIPinger(t)
//	mockKafkaPinger.Wg.Add(1)
//	mockKafkaPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	handler := NewHandler(mockRedisPinger, mockKafkaPinger)
//	fiberApp := fiber.New()
//	fiberApp.Get("/health/liveness", handler.Liveness)
//	fiberApp.Get("/health/readiness", handler.Readiness)
//
//	// Define a structure for specifying input and output data  of a single test case
//	tests := []struct {
//		testcode     int
//		data         []byte
//		description  string // description of the test case
//		verb         string // http verb
//		route        string // route path to test
//		expectedCode int    // expected HTTP status code
//	}{
//		// First test case
//		{
//			testcode:     1,
//			data:         []byte(""),
//			description:  "Liveness",
//			verb:         "GET",
//			route:        "/health/liveness",
//			expectedCode: 200,
//		},
//		{
//			testcode:     2,
//			data:         []byte(""),
//			description:  "Readiness",
//			verb:         "GET",
//			route:        "/health/readiness",
//			expectedCode: 422,
//		},
//	}
//
//	// Iterate through test single test cases
//	for _, test := range tests {
//
//		// Create a new http request with the route from the test case
//		req := httptest.NewRequest(test.verb, test.route, bytes.NewBuffer(test.data))
//		req.Header.Set("Content-Type", "application/json")
//		req.Header.Add("X-SSO-TenantCode", "T9999")
//		req.Header.Add("X-SSO-UserName", "UnitTest")
//		req.Header.Add("X-Real-IP", "127.0.0.1")
//		req.Header.Add("X-CORRELATION-ID", "12300000-0000-0000-0000-000000010001")
//
//		// Perform the request plain with the app,
//		// the second argument is a request latency
//		// (set to -1 for no latency)
//		resp, _ := fiberApp.Test(req, -1)
//
//		if test.testcode == 2 {
//			mockRedisPinger.Wg.Wait()
//			// mockCommandMongoPinger.Wg.Wait()
//			// mockQueryMongoPinger.Wg.Wait()
//			// mockRejectMongoPinger.Wg.Wait()
//			mockKafkaPinger.Wg.Wait()
//		}
//
//		defer resp.Body.Close()
//
//		// Verify, if the status code is as expected
//		assert.Equalf(t, test.expectedCode, resp.StatusCode, test.description)
//	}
//}
//
//func TestHealthQueryMongoFailed(t *testing.T) {
//	mockRedisPinger := infrastructurepingermocks.NewIPinger(t)
//	mockRedisPinger.Wg.Add(1)
//	mockRedisPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockCommandMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockCommandMongoPinger.Wg.Add(1)
//	// mockCommandMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockQueryMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockQueryMongoPinger.Wg.Add(1)
//	// mockQueryMongoPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	// mockRejectMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockRejectMongoPinger.Wg.Add(1)
//	// mockRejectMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	mockKafkaPinger := infrastructurepingermocks.NewIPinger(t)
//	mockKafkaPinger.Wg.Add(1)
//	mockKafkaPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	handler := NewHandler(mockRedisPinger, mockKafkaPinger)
//	fiberApp := fiber.New()
//	fiberApp.Get("/health/liveness", handler.Liveness)
//	fiberApp.Get("/health/readiness", handler.Readiness)
//
//	// Define a structure for specifying input and output data  of a single test case
//	tests := []struct {
//		testcode     int
//		data         []byte
//		description  string // description of the test case
//		verb         string // http verb
//		route        string // route path to test
//		expectedCode int    // expected HTTP status code
//	}{
//		// First test case
//		{
//			testcode:     1,
//			data:         []byte(""),
//			description:  "Liveness",
//			verb:         "GET",
//			route:        "/health/liveness",
//			expectedCode: 200,
//		},
//		{
//			testcode:     2,
//			data:         []byte(""),
//			description:  "Readiness",
//			verb:         "GET",
//			route:        "/health/readiness",
//			expectedCode: 422,
//		},
//	}
//
//	// Iterate through test single test cases
//	for _, test := range tests {
//
//		// Create a new http request with the route from the test case
//		req := httptest.NewRequest(test.verb, test.route, bytes.NewBuffer(test.data))
//		req.Header.Set("Content-Type", "application/json")
//		req.Header.Add("X-SSO-TenantCode", "T9999")
//		req.Header.Add("X-SSO-UserName", "UnitTest")
//		req.Header.Add("X-Real-IP", "127.0.0.1")
//		req.Header.Add("X-CORRELATION-ID", "12300000-0000-0000-0000-000000010001")
//
//		// Perform the request plain with the app,
//		// the second argument is a request latency
//		// (set to -1 for no latency)
//		resp, _ := fiberApp.Test(req, -1)
//
//		if test.testcode == 2 {
//			mockRedisPinger.Wg.Wait()
//			// mockCommandMongoPinger.Wg.Wait()
//			// mockQueryMongoPinger.Wg.Wait()
//			// mockRejectMongoPinger.Wg.Wait()
//			mockKafkaPinger.Wg.Wait()
//		}
//
//		defer resp.Body.Close()
//
//		// Verify, if the status code is as expected
//		assert.Equalf(t, test.expectedCode, resp.StatusCode, test.description)
//	}
//}
//
//func TestHealthRejectMongoFailed(t *testing.T) {
//	mockRedisPinger := infrastructurepingermocks.NewIPinger(t)
//	mockRedisPinger.Wg.Add(1)
//	mockRedisPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockCommandMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockCommandMongoPinger.Wg.Add(1)
//	// mockCommandMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockQueryMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockQueryMongoPinger.Wg.Add(1)
//	// mockQueryMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockRejectMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockRejectMongoPinger.Wg.Add(1)
//	// mockRejectMongoPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	mockKafkaPinger := infrastructurepingermocks.NewIPinger(t)
//	mockKafkaPinger.Wg.Add(1)
//	mockKafkaPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	handler := NewHandler(mockRedisPinger, mockKafkaPinger)
//	fiberApp := fiber.New()
//	fiberApp.Get("/health/liveness", handler.Liveness)
//	fiberApp.Get("/health/readiness", handler.Readiness)
//
//	// Define a structure for specifying input and output data  of a single test case
//	tests := []struct {
//		testcode     int
//		data         []byte
//		description  string // description of the test case
//		verb         string // http verb
//		route        string // route path to test
//		expectedCode int    // expected HTTP status code
//	}{
//		// First test case
//		{
//			testcode:     1,
//			data:         []byte(""),
//			description:  "Liveness",
//			verb:         "GET",
//			route:        "/health/liveness",
//			expectedCode: 200,
//		},
//		{
//			testcode:     2,
//			data:         []byte(""),
//			description:  "Readiness",
//			verb:         "GET",
//			route:        "/health/readiness",
//			expectedCode: 422,
//		},
//	}
//
//	// Iterate through test single test cases
//	for _, test := range tests {
//
//		// Create a new http request with the route from the test case
//		req := httptest.NewRequest(test.verb, test.route, bytes.NewBuffer(test.data))
//		req.Header.Set("Content-Type", "application/json")
//		req.Header.Add("X-SSO-TenantCode", "T9999")
//		req.Header.Add("X-SSO-UserName", "UnitTest")
//		req.Header.Add("X-Real-IP", "127.0.0.1")
//		req.Header.Add("X-CORRELATION-ID", "12300000-0000-0000-0000-000000010001")
//
//		// Perform the request plain with the app,
//		// the second argument is a request latency
//		// (set to -1 for no latency)
//		resp, _ := fiberApp.Test(req, -1)
//
//		if test.testcode == 2 {
//			mockRedisPinger.Wg.Wait()
//			// mockCommandMongoPinger.Wg.Wait()
//			// mockQueryMongoPinger.Wg.Wait()
//			// mockRejectMongoPinger.Wg.Wait()
//			mockKafkaPinger.Wg.Wait()
//		}
//
//		defer resp.Body.Close()
//
//		// Verify, if the status code is as expected
//		assert.Equalf(t, test.expectedCode, resp.StatusCode, test.description)
//	}
//}
//
//func TestHealthKafkaFailed(t *testing.T) {
//	mockRedisPinger := infrastructurepingermocks.NewIPinger(t)
//	mockRedisPinger.Wg.Add(1)
//	mockRedisPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockCommandMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockCommandMongoPinger.Wg.Add(1)
//	// mockCommandMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockQueryMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockQueryMongoPinger.Wg.Add(1)
//	// mockQueryMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	// mockRejectMongoPinger := infrastructurepingermocks.NewIPinger(t)
//	// mockRejectMongoPinger.Wg.Add(1)
//	// mockRejectMongoPinger.EXPECT().Ping(mock.Anything).Return(nil)
//
//	mockKafkaPinger := infrastructurepingermocks.NewIPinger(t)
//	mockKafkaPinger.Wg.Add(1)
//	mockKafkaPinger.EXPECT().Ping(mock.Anything).Return(errors.New("Unable To Connect To Server"))
//
//	handler := NewHandler(mockRedisPinger, mockKafkaPinger)
//	fiberApp := fiber.New()
//	fiberApp.Get("/health/liveness", handler.Liveness)
//	fiberApp.Get("/health/readiness", handler.Readiness)
//
//	// Define a structure for specifying input and output data  of a single test case
//	tests := []struct {
//		testcode     int
//		data         []byte
//		description  string // description of the test case
//		verb         string // http verb
//		route        string // route path to test
//		expectedCode int    // expected HTTP status code
//	}{
//		// First test case
//		{
//			testcode:     1,
//			data:         []byte(""),
//			description:  "Liveness",
//			verb:         "GET",
//			route:        "/health/liveness",
//			expectedCode: 200,
//		},
//		{
//			testcode:     2,
//			data:         []byte(""),
//			description:  "Readiness",
//			verb:         "GET",
//			route:        "/health/readiness",
//			expectedCode: 422,
//		},
//	}
//
//	// Iterate through test single test cases
//	for _, test := range tests {
//
//		// Create a new http request with the route from the test case
//		req := httptest.NewRequest(test.verb, test.route, bytes.NewBuffer(test.data))
//		req.Header.Set("Content-Type", "application/json")
//		req.Header.Add("X-SSO-TenantCode", "T9999")
//		req.Header.Add("X-SSO-UserName", "UnitTest")
//		req.Header.Add("X-Real-IP", "127.0.0.1")
//		req.Header.Add("X-CORRELATION-ID", "12300000-0000-0000-0000-000000010001")
//
//		// Perform the request plain with the app,
//		// the second argument is a request latency
//		// (set to -1 for no latency)
//		resp, _ := fiberApp.Test(req, -1)
//
//		if test.testcode == 2 {
//			mockRedisPinger.Wg.Wait()
//			// mockCommandMongoPinger.Wg.Wait()
//			// mockQueryMongoPinger.Wg.Wait()
//			// mockRejectMongoPinger.Wg.Wait()
//			mockKafkaPinger.Wg.Wait()
//		}
//
//		defer resp.Body.Close()
//
//		// Verify, if the status code is as expected
//		assert.Equalf(t, test.expectedCode, resp.StatusCode, test.description)
//	}
//}
