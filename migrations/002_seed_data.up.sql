-- ユーザー
INSERT INTO users (name, email) VALUES
    ('山田 太郎', 'yamada@example.com'),
    ('佐藤 花子', 'sato@example.com'),
    ('田中 健一', 'tanaka@example.com');

-- 会議室
INSERT INTO rooms (name, capacity, equipments) VALUES
    ('会議室A（大）', 20, 'プロジェクター、ホワイトボード、ビデオ会議システム'),
    ('会議室B（中）', 10, 'ホワイトボード、モニター'),
    ('集中ルーム（小）', 2, 'ホワイトボード');

-- 予約データ
INSERT INTO reservations (room_id, user_id, start_at, end_at, num_participants) VALUES
    -- 会議室A: 2026/05/01 10:00 - 11:00
    (1, 1, '2026-05-01 10:00:00', '2026-05-01 11:00:00', 10),
    -- 会議室B: 2026/05/01 13:00 - 14:30
    (2, 2, '2026-05-01 13:00:00', '2026-05-01 14:30:00', 5),
    -- 集中ルーム: 2026/05/02 15:00 - 15:30
    (3, 3, '2026-05-02 15:00:00', '2026-05-02 15:30:00', 2);
