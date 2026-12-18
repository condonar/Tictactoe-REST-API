CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    login VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(60) NOT NULL
);

CREATE TABLE IF NOT EXISTS games (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    cells INTEGER[] NOT NULL,
    opponent VARCHAR(8) NOT NULL,
    status VARCHAR(15),
    second_player_id UUID REFERENCES users(id),
    turn_user_id UUID REFERENCES users(id),
    winner_id UUID REFERENCES users(id)
);