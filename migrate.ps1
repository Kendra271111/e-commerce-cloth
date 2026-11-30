$env:GOOSE_DRIVER = "postgres"
$env:GOOSE_DBSTRING = "host=localhost port=5432 user=postgres password=root dbname=ecommerce sslmode=disable"

goose -dir migrations $args