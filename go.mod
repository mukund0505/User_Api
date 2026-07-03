module user-api

go 1.22

require (
	github.com/go-chi/chi/v5 v5.0.12
	github.com/go-playground/validator/v10 v10.20.0
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.6.0
	github.com/joho/godotenv v1.5.1
	golang.org/x/crypto v0.23.0
)

require (
	github.com/gabriel-vasile/mimetype v1.4.3 // indirect
	github.com/go-playground/locales v0.14.1 // indirect
	github.com/go-playground/universal-translator v0.18.1 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20221227161230-091c0ba34f0a // indirect
	github.com/jackc/puddle/v2 v2.2.1 // indirect
	github.com/leodido/go-urn v1.4.0 // indirect
	golang.org/x/net v0.21.0 // indirect
	golang.org/x/sync v0.1.0 // indirect
	golang.org/x/sys v0.20.0 // indirect
	golang.org/x/text v0.15.0 // indirect
)

replace (
	golang.org/x/crypto => github.com/golang/crypto v0.23.0
	golang.org/x/mod => github.com/golang/mod v0.8.0
	golang.org/x/net => github.com/golang/net v0.21.0
	golang.org/x/sync => github.com/golang/sync v0.1.0
	golang.org/x/sys => github.com/golang/sys v0.20.0
	golang.org/x/term => github.com/golang/term v0.20.0
	golang.org/x/text => github.com/golang/text v0.15.0
	golang.org/x/tools => github.com/golang/tools v0.6.0
	golang.org/x/xerrors => github.com/golang/xerrors v0.0.0-20191204190536-9bdfabe68543
	gopkg.in/check.v1 => github.com/go-check/check v0.0.0-20161208181325-20d25e280405
	gopkg.in/yaml.v3 => github.com/go-yaml/yaml/v3 v3.0.1
)
