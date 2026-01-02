package entity

import "time"

type User struct {
    ID           uint
    Email        string
    PasswordHash string
    CreatedAt    time.Time
    UpdatedAt    time.Time
    Profile      Profile
}

type Profile struct {
    ID        uint
    UserID    uint
    FullName  string
    CreatedAt time.Time
    UpdatedAt time.Time
}
