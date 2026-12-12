CREATE TABLE IF NOT EXISTS workouts (
    id    INTEGER PRIMARY KEY,
    date  TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS exercises (
    id          INTEGER PRIMARY KEY,
    workout_id  INTEGER NOT NULL REFERENCES workouts(id) ON DELETE CASCADE,
    position    INTEGER NOT NULL,
    name        TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS sets (
    id           INTEGER PRIMARY KEY,
    exercise_id  INTEGER NOT NULL REFERENCES exercises(id) ON DELETE CASCADE,
    position     INTEGER NOT NULL,
    reps         INTEGER NOT NULL CHECK (reps > 0),
    weight_kg    REAL    NOT NULL CHECK (weight_kg >= 0)
);