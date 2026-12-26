package cache

type Cache[T any] interface {
	InitialiseCache([]T)
}
