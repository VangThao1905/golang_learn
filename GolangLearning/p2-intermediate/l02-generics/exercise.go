package generics

func Map[T, U any](s []T, f func(T) U) []U             { panic("TODO") }
func Filter[T any](s []T, f func(T) bool) []T          { panic("TODO") }
func Reduce[T, A any](s []T, init A, f func(A, T) A) A { panic("TODO") }

// Set tập hợp phần tử comparable.
type Set[T comparable] struct{}

func NewSet[T comparable]() *Set[T] { panic("TODO") }
func (s *Set[T]) Add(v T)           { panic("TODO") }
func (s *Set[T]) Has(v T) bool      { panic("TODO") }
func (s *Set[T]) Len() int          { panic("TODO") }
