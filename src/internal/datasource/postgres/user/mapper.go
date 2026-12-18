package user

import userservice "tictactoe/internal/domain/service/user"

func ToDatasourceFromDomain(user userservice.User) UserModel {
	return UserModel{
		ID:       user.ID,
		Login:    user.Login,
		Password: user.Password,
	}
}

func FromDatasourceToDomain(user UserModel) userservice.User {
	return userservice.User{
		ID:       user.ID,
		Login:    user.Login,
		Password: user.Password,
	}
}
