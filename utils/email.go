package utils

import (
    "errors"
    "fmt"
    "net/smtp"
)

func SendEmail(to string, subject string, body string) error {
    secrets := ReadAllSecrets()
    from := secrets["SMTP_USER"]
    password := secrets["SMTP_PASS"]
    if from == "" || password == "" {
        return errors.New("SMTP_USER and SMTP_PASS must be set in config/secrets.env")
    }

    smtpHost := "smtp.gmail.com"
    smtpPort := "587"

    message := []byte("Subject: " + subject + "\r\n" +
        "\r\n" + body)

    auth := smtp.PlainAuth("", from, password, smtpHost)

    err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, message)
    if err != nil {
		fmt.Println("SendEmail - Error: " + err.Error())
        return err
    }

    fmt.Println("Email Sent Successfully!")
    return nil
}
