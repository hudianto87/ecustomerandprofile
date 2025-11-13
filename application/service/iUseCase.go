package applicationservice

import "context"

type IUseCase[TInput any, TOutput any] interface {
	Execute(ctx context.Context, input TInput) (TOutput, error)
}
