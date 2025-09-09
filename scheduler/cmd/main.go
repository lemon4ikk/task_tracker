package main

import "scheduler/internal/app"

//"scheduler/internal/app"

/* const (
	topic = "EMAIL_SENDING_TASKS"
)

type Email struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
	To      string `json:"to"`
}

const subject = "Отчет о задачах за сутки" */

func main() {
	/* p, err := b.NewProducer([]string{"localhost:9092"})
	if err != nil {
		fmt.Println("/")
	}

	msg := Email{Subject: subject, Body: "Сообщение из продюсера", To: "user"}
	value, _ := json.Marshal(msg)

	if err = p.Produce(value, topic); err != nil {
		fmt.Println(err.Error())
	} */

	app.Run()
}
