-- 1. ユーザーテーブル
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL
);

-- 2. 会議室テーブル
CREATE TABLE rooms (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    capacity INT NOT NULL CHECK (capacity > 0),
    equipments TEXT NOT NULL DEFAULT ''
);

-- 3. 予約テーブル
CREATE TABLE reservations (
    id SERIAL PRIMARY KEY,
    room_id INT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    start_at TIMESTAMP NOT NULL,
    end_at TIMESTAMP NOT NULL,
    num_participants INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- 制約: 開始時間は終了時間より前であること
    CONSTRAINT check_reservation_time CHECK (start_at < end_at),
    -- 制約: 参加人数は1名以上
    CONSTRAINT check_participants CHECK (num_participants > 0)
);

-- 予約の重複チェック用 (room_idを指定して、時間が重なるものを探すため)
CREATE INDEX idx_reservations_room_time ON reservations (room_id, start_at, end_at);

-- ユーザーごとの予約一覧表示用
CREATE INDEX idx_reservations_user_id ON reservations (user_id);
