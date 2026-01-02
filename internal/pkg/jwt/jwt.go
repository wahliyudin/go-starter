package jwt

import (
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type Manager struct {
    secret []byte
    ttl    time.Duration
}

func New(secret string, ttl time.Duration) *Manager {
    return &Manager{secret: []byte(secret), ttl: ttl}
}

func (m *Manager) Generate(userID uint) (string, time.Time, error) {
    now := time.Now()
    exp := now.Add(m.ttl)

    claims := jwt.RegisteredClaims{
        Subject:   fmt.Sprintf("%d", userID),
        IssuedAt:  jwt.NewNumericDate(now),
        ExpiresAt: jwt.NewNumericDate(exp),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signed, err := token.SignedString(m.secret)
    if err != nil {
        return "", time.Time{}, err
    }

    return signed, exp, nil
}

func (m *Manager) Parse(tokenString string) (uint, error) {
    parsed, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
        if token.Method != jwt.SigningMethodHS256 {
            return nil, fmt.Errorf("unexpected signing method")
        }
        return m.secret, nil
    })
    if err != nil {
        return 0, err
    }

    claims, ok := parsed.Claims.(*jwt.RegisteredClaims)
    if !ok || !parsed.Valid {
        return 0, fmt.Errorf("invalid token")
    }

    var userID uint
    _, err = fmt.Sscanf(claims.Subject, "%d", &userID)
    if err != nil {
        return 0, fmt.Errorf("invalid subject")
    }

    return userID, nil
}
