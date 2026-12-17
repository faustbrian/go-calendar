# Troubleshooting

[Documentation map](index.md) · [Repository README](../README.md)
[Next: API reference](api.md)

## `ErrInvalidDate`

Check the 1–9999 range, Gregorian month length, and zero values. Parsing accepts
only `YYYY-MM-DD` ASCII text.

## `ErrNonexistent` or `ErrAmbiguous`

The local wall value crosses a timezone transition. Choose a domain policy;
do not retry with a random location or fabricate an offset.

## `ErrSearchLimit`

The calendar is closed longer than the supplied budget or the budget is zero.
Inspect weekend/holiday configuration before increasing it.

## Timezone results changed

Compare Go, OS/container tzdata, zone identity, and stored policy versions. Run
`scripts/check.sh test` and review the corpus.

## Integration cannot start

The integration tests need the `integration` tag and a disposable database in
`POSTGRES_URL`; CI provides a PostgreSQL service container. Never point
verification at a production database.
