package handler

import (
	"github.com/gofiber/fiber/v2"
)

type handler struct {
	//redisPinger infrastructurepinger.IPinger
	// commandmongoPinger infrastructurepinger.IPinger
	// querymongoPinger   infrastructurepinger.IPinger
	// rejectmongoPinger  infrastructurepinger.IPinger
	//kafkaPinger infrastructurepinger.IPinger
}

// func NewHandler(redisPinger infrastructurepinger.IPinger, commandmongoPinger infrastructurepinger.IPinger, querymongoPinger infrastructurepinger.IPinger, rejectmongoPinger infrastructurepinger.IPinger, kafkaPinger infrastructurepinger.IPinger) *handler {
func NewHandler() *handler {
	return &handler{}
}

//func (handler *handler) pingAll(ctx context.Context) error {
//	redisStatus := make(chan string)
//	// commandMongoStatus := make(chan string)
//	// queryMongoStatus := make(chan string)
//	// rejectMongoStatus := make(chan string)
//	kafkaStatus := make(chan string)
//
//	//redis
//	go func() {
//		err := handler.redisPinger.Ping(ctx)
//		if err != nil {
//			redisStatus <- "Unable to connect to redis : " + err.Error()
//		} else {
//			redisStatus <- ""
//		}
//	}()
//
//	//mongodb
//	// go func() {
//	// 	err := handler.commandmongoPinger.Ping(ctx)
//	// 	if err != nil {
//	// 		commandMongoStatus <- "Unable to connect to mongodb : " + err.Error()
//	// 	} else {
//	// 		commandMongoStatus <- ""
//	// 	}
//	// }()
//
//	// go func() {
//	// 	err := handler.querymongoPinger.Ping(ctx)
//	// 	if err != nil {
//	// 		queryMongoStatus <- "Unable to connect to mongodb : " + err.Error()
//	// 	} else {
//	// 		queryMongoStatus <- ""
//	// 	}
//	// }()
//
//	// go func() {
//	// 	err := handler.rejectmongoPinger.Ping(ctx)
//	// 	if err != nil {
//	// 		rejectMongoStatus <- "Unable to connect to mongodb : " + err.Error()
//	// 	} else {
//	// 		rejectMongoStatus <- ""
//	// 	}
//	// }()
//
//	//kafka
//	go func() {
//		err := handler.kafkaPinger.Ping(ctx)
//		if err != nil {
//			kafkaStatus <- "Unable to connect to kafka : " + err.Error()
//		} else {
//			kafkaStatus <- ""
//		}
//	}()
//
//	redisResult := <-redisStatus
//	if redisResult != "" {
//		return errors.New(redisResult)
//	}
//
//	// commandMongoResult := <-commandMongoStatus
//	// if commandMongoResult != "" {
//	// 	return errors.New(commandMongoResult)
//	// }
//
//	// queryMongoResult := <-queryMongoStatus
//	// if queryMongoResult != "" {
//	// 	return errors.New(queryMongoResult)
//	// }
//
//	// rejectMongoResult := <-rejectMongoStatus
//	// if rejectMongoResult != "" {
//	// 	return errors.New(rejectMongoResult)
//	// }
//
//	kafkaResult := <-kafkaStatus
//	if kafkaResult != "" {
//		return errors.New(kafkaResult)
//	}
//
//	return nil
//}

// Liveness
// @Summary Show the status of server.
// @Description get the liveness status of server.
// @Tags datamaster
// @Accept */*
// @Produce plain
// @Success 200 {string}	string	"OK"
// @Router /health/liveness [get]
func (handler *handler) Liveness(fiberCtx *fiber.Ctx) error {
	return fiberCtx.Status(fiber.StatusOK).SendString("OK")
}

// Readiness
// @Summary Show the readiness status of server.
// @Description get the readiness status of server.
// @Tags datamaster
// @Accept */*
// @Produce plain
// @Success 200 {string}	string	"OK"
// @Router /health/readiness [get]
func (handler *handler) Readiness(fiberCtx *fiber.Ctx) error {
	statusCode := 200
	statusMessage := "OK"

	return fiberCtx.Status(statusCode).SendString(statusMessage)
}
