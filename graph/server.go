package graph

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/stephenafamo/bob"
)

type Resolver struct{ DB bob.DB }

func (r *Resolver) Query() QueryResolver { return r }
func NewOwner(ctx context.Context, issuer, audience, owner string) (func(http.Handler) http.Handler, error) {
	if !strings.HasPrefix(issuer, "https://") || audience == "" || owner == "" {
		return nil, errors.New("missing owner authentication")
	}
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, err
	}
	verifier := provider.Verifier(&oidc.Config{ClientID: audience})
	return func(next http.Handler) http.Handler { return requireOwner(next, owner, verifier) }, nil
}

func secured(db bob.DB, owner string, verifier *oidc.IDTokenVerifier) http.Handler {
	return requireOwner(Handler(db), owner, verifier)
}

func Handler(db bob.DB) http.Handler {
	srv := handler.New(NewExecutableSchema(Config{Resolvers: &Resolver{DB: db}}))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.FixedComplexityLimit(150))
	srv.AroundFields(func(ctx context.Context, next graphql.Resolver) (any, error) {
		if IsHeartReaderOnly(ctx) {
			fc := graphql.GetFieldContext(ctx)
			if fc != nil && fc.Object == "Query" && fc.Field.Name != "latest_heart_rate" && fc.Field.Name != "__typename" {
				return nil, errors.New("forbidden")
			}
		}
		return next(ctx)
	})
	return http.MaxBytesHandler(srv, 64<<10)
}

func requireOwner(next http.Handler, owner string, verifier *oidc.IDTokenVerifier) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		id, err := verifier.Verify(ctx, token)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if id.Subject != owner {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var claims struct {
			Roles map[string]any `json:"urn:zitadel:iam:org:project:roles"`
		}
		if err := id.Claims(&claims); err != nil {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if _, ok := claims.Roles["health-connect-owner"]; !ok {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
