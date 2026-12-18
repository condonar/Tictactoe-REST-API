package user

import userservice "tictactoe/internal/domain/service/user"

func FromWebToDomain(request SignUpRequest) userservice.User {
	return userservice.User{
		Login:    request.Login,
		Password: request.Password,
	}
}

func ToWebFromDomain(user userservice.User) SignUpResponse {
	return SignUpResponse{
		Login: user.Login,
	}
}

func ToUserResponse(user userservice.User) UserResponse {
	return UserResponse{
		ID:    user.ID.String(),
		Login: user.Login,
	}
}
