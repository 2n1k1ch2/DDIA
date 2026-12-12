INSERT INTO default.events
SELECT toDateTime('2026-09-01 00:00:00') + (number % (91 * 86400)) AS event_time,
 multiIf(r < 55, 'view', r < 80, 'click', r < 90, 'add_to_cart', r < 98, 'purchase', 'refund') AS event_type,
 toUInt64(1 + cityHash64(number) % 100000) AS user_id,
 arrayElement(['RU','US','DE','FR','CN'], 1 + cityHash64(number, 5) % 5) AS country,
 if(event_type IN ('view', 'click'), toDecimal64(0, 2), toDecimal64(1 + pow(randCanonical(), 3) * 10000, 2)) AS amount
FROM (SELECT number, rand() % 100 AS r FROM numbers(10000000));
