CREATE TABLE users (
    uuid uuid PRIMARY KEY,
    login text NOT NULL UNIQUE,
    password text NOT NULL
);

CREATE TABLE games (
    uuid text PRIMARY KEY,
    board jsonb NOT NULL,
    state text NOT NULL DEFAULT 'waiting_for_players',
    player1_uuid text NOT NULL DEFAULT '',
    player2_uuid text NOT NULL DEFAULT '',
    player1_symbol integer NOT NULL DEFAULT 1,
    player2_symbol integer NOT NULL DEFAULT 2,
    current_turn text NOT NULL DEFAULT '',
    winner_uuid text NOT NULL DEFAULT '',
    vs_computer boolean NOT NULL DEFAULT false
);
