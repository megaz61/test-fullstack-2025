package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// Data user yang disimpan
type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Buat hash password
func hashPassword(password string) string {
	sum := sha1.Sum([]byte(password))
	return hex.EncodeToString(sum[:])
}

func main() {
	// Setup server dan database
	app := fiber.New()
	db := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	ctx := context.Background()

	// Daftar akun baru
	app.Post("/register", func(c *fiber.Ctx) error {
		// Terima data dari user
		var input struct {
			Username string `json:"username"`
			Realname string `json:"realname"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		// Cek apakah data lengkap
		if c.BodyParser(&input) != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Data tidak valid"})
		}

		if input.Username == "" || input.Realname == "" ||
			input.Email == "" || input.Password == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Semua field harus diisi"})
		}

		// Buat data user baru
		newUser := User{
			Realname: input.Realname,
			Email:    input.Email,
			Password: hashPassword(input.Password),
		}

		// Simpan ke database
		key := "user_" + input.Username
		userData, _ := json.Marshal(newUser)

		if db.Set(ctx, key, userData, 0).Err() != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan data"})
		}

		return c.JSON(fiber.Map{"message": "Akun berhasil dibuat"})
	})

	// Login ke akun
	app.Post("/login", func(c *fiber.Ctx) error {
		// Terima data login
		var input struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		if c.BodyParser(&input) != nil || input.Username == "" || input.Password == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Username dan password harus diisi"})
		}

		// Cari data user di database
		key := "user_" + input.Username
		userData, err := db.Get(ctx, key).Result()

		if err == redis.Nil {
			return c.Status(401).JSON(fiber.Map{"error": "Username tidak ditemukan"})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal mengakses database"})
		}

		// Baca data user
		var user User
		if json.Unmarshal([]byte(userData), &user) != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Data user rusak"})
		}

		// Cek password
		if hashPassword(input.Password) != user.Password {
			return c.Status(401).JSON(fiber.Map{"error": "Password salah"})
		}

		// Login berhasil
		return c.JSON(fiber.Map{
			"message":  "Login berhasil",
			"username": input.Username,
			"realname": user.Realname,
			"email":    user.Email,
		})
	})

	log.Println("Server berjalan di http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}
