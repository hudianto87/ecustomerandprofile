package coreevents

type IEvent interface {
	GetType() string
	GetVersion() string
}
