package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

var (
	jwksOnce sync.Once
	jwksObj  *keyfunc.JWKS
	jwksErr  error
)

func getJWKS() (*keyfunc.JWKS, error) {
	jwksOnce.Do(func() {
		region := os.Getenv("COGNITO_REGION")
		pool := os.Getenv("COGNITO_USER_POOL_ID")
		if region == "" || pool == "" {
			jwksErr = errors.New("missing COGNITO_REGION or COGNITO_USER_POOL_ID")
			return
		}

		url := fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s/.well-known/jwks.json", region, pool)
		jwksObj, jwksErr = keyfunc.Get(url, keyfunc.Options{
			RefreshInterval:   time.Hour,
			RefreshTimeout:    10 * time.Second,
			RefreshUnknownKID: true,
		})
	})

	return jwksObj, jwksErr
}

// CognitoAuth validates a Cognito JWT access token in the Authorization header.
func CognitoAuth() fiber.Handler {
	region := os.Getenv("COGNITO_REGION")
	pool := os.Getenv("COGNITO_USER_POOL_ID")
	clientID := os.Getenv("COGNITO_CLIENT_ID")
	requiredScope := os.Getenv("COGNITO_ALLOWED_SCOPE")
	issuer := fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s", region, pool)

	return func(c *fiber.Ctx) error {
		jwks, err := getJWKS()
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "auth config error"})
		}

		auth := c.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "missing bearer token"})
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		parser := jwt.Parser{ValidMethods: []string{"RS256"}}
		token, err := parser.Parse(tokenStr, jwks.Keyfunc)
		if err != nil || !token.Valid {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid token"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid claims"})
		}

		if iss, _ := claims["iss"].(string); iss != issuer {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "bad issuer"})
		}

		if aud, _ := claims["client_id"].(string); clientID != "" && aud != clientID {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "bad audience"})
		}

		if tu, _ := claims["token_use"].(string); tu != "access" {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "wrong token type"})
		}

		if requiredScope != "" {
			if scope, _ := claims["scope"].(string); !strings.Contains(scope, requiredScope) {
				return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
			}
		}

		c.Locals("claims", claims)
		return c.Next()
	}
}
