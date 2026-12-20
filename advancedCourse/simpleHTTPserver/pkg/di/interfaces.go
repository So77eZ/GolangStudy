package di

import "GolangCourse/advancedCourse/simpleHTTPserver/internal/user"

// IStatRepository описывает запись перехода по ID ссылки.
type IStatRepository interface {
	AddClick(linkId uint)
}

// IUserRepository описывает операции с пользователями для регистрации и входа.
type IUserRepository interface {
	Create(user *user.User) (*user.User, error)
	GetByEmail(email string) (*user.User, error)
	GetByName(name string) (*user.User, error)
}
