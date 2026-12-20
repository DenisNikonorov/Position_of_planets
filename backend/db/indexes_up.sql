-- Индекс под фильтр списка планет:
-- WHERE status = 'published' AND distance_from_sun <= maxDist
CREATE INDEX IF NOT EXISTS idx_planets_status_distance
    ON planets (status, distance_from_sun);
