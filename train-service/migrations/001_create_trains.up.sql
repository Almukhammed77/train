-- Stations
CREATE TABLE IF NOT EXISTS stations (
    id   VARCHAR(50) PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    city VARCHAR(100) NOT NULL,
    code VARCHAR(10)  NOT NULL UNIQUE
);

-- Trains
CREATE TABLE IF NOT EXISTS trains (
    id       VARCHAR(50)  PRIMARY KEY,
    number   VARCHAR(20)  NOT NULL,
    name     VARCHAR(100) NOT NULL,
    type     VARCHAR(20)  NOT NULL, -- talgo | lux | coupe
    amenities TEXT[] NOT NULL DEFAULT '{}'
);

-- Routes (расписание)
CREATE TABLE IF NOT EXISTS routes (
    id             VARCHAR(50)  PRIMARY KEY,
    train_id       VARCHAR(50)  NOT NULL REFERENCES trains(id),
    origin_id      VARCHAR(50)  NOT NULL REFERENCES stations(id),
    destination_id VARCHAR(50)  NOT NULL REFERENCES stations(id),
    departure_at   TIMESTAMPTZ  NOT NULL,
    arrival_at     TIMESTAMPTZ  NOT NULL,
    duration_min   INT          NOT NULL,
    price_econom   NUMERIC(10,2) NOT NULL,
    price_coupe    NUMERIC(10,2) NOT NULL,
    price_lux      NUMERIC(10,2) NOT NULL
);

-- Route stops (промежуточные остановки)
CREATE TABLE IF NOT EXISTS route_stops (
    id             SERIAL PRIMARY KEY,
    route_id       VARCHAR(50)  NOT NULL REFERENCES routes(id),
    station_id     VARCHAR(50)  NOT NULL REFERENCES stations(id),
    arrival_time   TIME,
    departure_time TIME,
    stop_order     INT          NOT NULL
);

-- Cars (вагоны)
CREATE TABLE IF NOT EXISTS cars (
    id        VARCHAR(50)  PRIMARY KEY,
    route_id  VARCHAR(50)  NOT NULL REFERENCES routes(id),
    number    INT          NOT NULL,
    class     VARCHAR(20)  NOT NULL, -- econom | coupe | lux
    amenities TEXT[] NOT NULL DEFAULT '{}'
);

-- Seats (места)
CREATE TABLE IF NOT EXISTS seats (
    id          VARCHAR(50)  PRIMARY KEY,
    car_id      VARCHAR(50)  NOT NULL REFERENCES cars(id),
    route_id    VARCHAR(50)  NOT NULL REFERENCES routes(id),
    car_number  INT          NOT NULL,
    seat_number INT          NOT NULL,
    class       VARCHAR(20)  NOT NULL,
    category    VARCHAR(30)  NOT NULL DEFAULT 'standard', -- standard | disabled | women | family
    is_occupied BOOLEAN      NOT NULL DEFAULT false,
    price       NUMERIC(10,2) NOT NULL,
    position    VARCHAR(10)  NOT NULL DEFAULT 'lower' -- upper | lower | side
);

CREATE INDEX IF NOT EXISTS idx_routes_origin_dest ON routes(origin_id, destination_id);
CREATE INDEX IF NOT EXISTS idx_routes_departure ON routes(departure_at);
CREATE INDEX IF NOT EXISTS idx_seats_route ON seats(route_id, is_occupied);

-- ══════════════════════════════════════════════
--  SEED DATA — реальные КЖД маршруты
-- ══════════════════════════════════════════════

-- Станции
INSERT INTO stations (id, name, city, code) VALUES
    ('ast',  'Нур-Султан (Астана)',       'Астана',    'AST'),
    ('alm',  'Алматы-1',                  'Алматы',    'ALM'),
    ('shm',  'Шымкент',                   'Шымкент',   'SHM'),
    ('akt',  'Актобе',                    'Актобе',    'AKT'),
    ('krd',  'Қарағанды',                 'Қарағанды', 'KRD'),
    ('aky',  'Ақадыр',                    'Ақадыр',    'AKY'),
    ('srs',  'Сары-Шаған',               'Сары-Шаған','SRS'),
    ('kzl',  'Қызылорда',                'Қызылорда', 'KZL'),
    ('trt',  'Тараз',                     'Тараз',     'TRT'),
    ('smk',  'Семей',                     'Семей',     'SMK')
ON CONFLICT DO NOTHING;

-- Поезда
INSERT INTO trains (id, number, name, type, amenities) VALUES
    ('t001', '001Ж', 'Тальго Астана', 'talgo',  ARRAY['wifi','conditioner','bio_toilet','restaurant','charging']),
    ('t002', '051Ж', 'Экспресс КЖД',  'lux',   ARRAY['conditioner','bio_toilet','charging','bedding']),
    ('t003', '017П', 'Казахстан',      'coupe', ARRAY['conditioner','bio_toilet']),
    ('t004', '003Ж', 'Тальго Алматы', 'talgo',  ARRAY['wifi','conditioner','bio_toilet','restaurant','charging']),
    ('t005', '083П', 'Жетысу',         'coupe', ARRAY['conditioner'])
ON CONFLICT DO NOTHING;

-- Маршруты (Астана — Алматы, туда и обратно)
INSERT INTO routes (id, train_id, origin_id, destination_id, departure_at, arrival_at, duration_min, price_econom, price_coupe, price_lux) VALUES
    -- Астана → Алматы (Тальго, 12 ч)
    ('r001', 't001', 'ast', 'alm', now() + interval '1 day' + time '08:00', now() + interval '1 day' + time '20:00', 720,  8500,  15000, 28000),
    ('r002', 't001', 'ast', 'alm', now() + interval '2 day' + time '08:00', now() + interval '2 day' + time '20:00', 720,  8500,  15000, 28000),
    ('r003', 't001', 'ast', 'alm', now() + interval '3 day' + time '08:00', now() + interval '3 day' + time '20:00', 720,  8500,  15000, 28000),
    -- Алматы → Астана
    ('r004', 't004', 'alm', 'ast', now() + interval '1 day' + time '09:00', now() + interval '1 day' + time '21:00', 720,  8500,  15000, 28000),
    ('r005', 't004', 'alm', 'ast', now() + interval '2 day' + time '09:00', now() + interval '2 day' + time '21:00', 720,  8500,  15000, 28000),
    -- Астана → Шымкент (купе, 18 ч)
    ('r006', 't003', 'ast', 'shm', now() + interval '1 day' + time '18:00', now() + interval '2 day' + time '12:00', 1080, 6200,  11500, 0),
    ('r007', 't003', 'ast', 'shm', now() + interval '2 day' + time '18:00', now() + interval '3 day' + time '12:00', 1080, 6200,  11500, 0),
    -- Шымкент → Астана
    ('r008', 't005', 'shm', 'ast', now() + interval '1 day' + time '17:00', now() + interval '2 day' + time '11:00', 1080, 6200,  11500, 0),
    -- Астана → Актобе
    ('r009', 't002', 'ast', 'akt', now() + interval '1 day' + time '22:00', now() + interval '2 day' + time '08:00', 600,  5500,  10000, 18000),
    -- Астана → Семей
    ('r010', 't003', 'ast', 'smk', now() + interval '1 day' + time '20:00', now() + interval '2 day' + time '09:00', 780,  5000,   9500, 0)
ON CONFLICT DO NOTHING;

-- Промежуточные остановки (Астана → Алматы через Ақадыр и Сары-Шаған)
INSERT INTO route_stops (route_id, station_id, arrival_time, departure_time, stop_order) VALUES
    ('r001', 'krd',  '11:30', '11:45', 1),
    ('r001', 'aky',  '13:20', '13:30', 2),
    ('r001', 'srs',  '15:00', '15:10', 3),
    ('r001', 'kzl',  '17:00', '17:15', 4),
    ('r006', 'krd',  '20:00', '20:15', 1),
    ('r006', 'kzl',  '02:00', '02:15', 2),
    ('r006', 'trt',  '07:00', '07:15', 3)
ON CONFLICT DO NOTHING;

-- Make sure down migration exists
