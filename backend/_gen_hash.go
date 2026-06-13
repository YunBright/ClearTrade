package main
import ("fmt"; "golang.org/x/crypto/bcrypt")
func main() {
  hash := "$2a$10$hFWj0TN/W.9HtzkfcnfYPuJFNunz9eKSAK6sRCj5xpDD.TL/SD6fa"
  err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("admin123"))
  fmt.Println("compare err:", err)
  h, _ := bcrypt.GenerateFromPassword([]byte("admin123"), 10)
  fmt.Println("new hash:", string(h))
}
