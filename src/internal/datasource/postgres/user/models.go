package user

import "github.com/google/uuid"

type UserModel struct {
	ID       uuid.UUID `db:"id"`
	Login    string    `db:"login"`
	Password string    `db:"password"`
}
