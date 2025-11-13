package applicationservice

type ILogger interface {
	Info(process string, correlationid string, step string, key string, val any)
	Error(process string, correlationid string, step string, key string, val any)
}
