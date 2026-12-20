package Server

import (
	"context"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
	"github.com/mohamadmahdizr/RestAPIProject/graph"
	"github.com/mohamadmahdizr/RestAPIProject/graph/resolver"
	"github.com/mohamadmahdizr/RestAPIProject/internal/utils"
	"github.com/vektah/gqlparser/v2/ast"
)

func (s *Server) createGraphQLHandler() *handler.Server {
	rvr := resolver.NewResolver(
		s.authService, s.productService,
		s.orderService, s.userServices,
		s.cartService,
	)
	schema := graph.NewExecutableSchema(graph.Config{Resolvers: rvr})

	srv := handler.New(schema)

	srv.AddTransport(transport.POST{})
	srv.AddTransport(transport.MultipartForm{})
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})
	return srv
}

func (s *Server) GraphQLHandler() gin.HandlerFunc {
	h := s.createGraphQLHandler()
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func (s *Server) GraphQLPlaygroundHandler() gin.HandlerFunc {
	h := playground.Handler("GraphQL Playground", "/graphql/")
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func (s *Server) GraphQLPublicPlaygroundHandler() gin.HandlerFunc {
	h := playground.Handler("GraphQL Playground(public)", "/graphql/public")
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func (s *Server) GraphQLProtectedPlaygroundHandler() gin.HandlerFunc {
	h := playground.Handler("GraphQL Playground(protected)", "/graphql/")
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func (s *Server) GraphqlMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get(utils.UserIDKey)
		userRole, _ := c.Get(utils.UserRoleKey)
		userEmail, _ := c.Get(utils.UserEmailKey)

		ctx := context.WithValue(c.Request.Context(), utils.UserIDKey, userID)
		ctx = context.WithValue(ctx, utils.UserRoleKey, userRole)
		ctx = context.WithValue(ctx, utils.UserEmailKey, userEmail)

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
