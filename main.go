package main

import (
	"CS2MarketBot/parser"
	"CS2MarketBot/usermgr"
	"fmt"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	bot, err := tgbotapi.NewBotAPI("")

	if err != nil {
		log.Panic(err)
	}

	bot.Debug = false

	log.Println("Successfully authorized:", bot.Self.UserName)

	mgr := usermgr.NewUserManager("DaBase/MarketBot.db")

	go func() {
		items := []string{
			"Clutch Case",
			"Recoil Case",
			"Dreams & Nightmares Case",
			"Sealed Dead Hand Terminal",
			"AWP | Queen's Gambit (Field-Tested)",
			"AK-47 | Nightwish (Minimal Wear)",
			"M4A1-S | Printstream (Field-Tested)",
			"AK-47 | Nightwish (Field-Tested)",
		}

		for {
			for _, item := range items {
				changeStr, currentPrice, jumped := parser.CheckPriceJump(item)

				if jumped {
					text := fmt.Sprintf("🚀<b>Attention! Price has significantly changed!</b>🚀\n\n"+
						"Item: <b>%s</b>\n"+
						"Current price: <b>%.2f</b>\n"+
						"12h change: <b>%s</b>", item, currentPrice, changeStr)

					subs, err := mgr.GetAll()

					if err == nil {
						for sub := range subs {
							msg := tgbotapi.NewMessage(int64(sub), text)
							msg.ParseMode = "HTML"
							bot.Send(msg)
						}
					}
				}

				time.Sleep(10 * time.Second)
			}
			time.Sleep(1 * time.Hour)
		}
	}()

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message == nil || !update.Message.IsCommand() {
			continue
		}

		chatID := update.Message.Chat.ID
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "")

		switch update.Message.Command() {
		case "start":
			msg.Text = "📈Hello! I`m Steam Market Analysis Bot. \nI track dynamics of CS2 market.\nIf You want to get actual info about prices, type /subscribe.\nType /help to see the list of avaliable commands."
		case "status":
			msgstr := "Bot only works with local memory for now."
			check, _ := mgr.Check(chatID)
			if check {
				msgstr += "\nYou are subscribed to Bot alerts."
			} else {
				msgstr += "\nYou are not subscribed to Bot alerts."
			}
			msg.Text = msgstr
		case "help":
			msg.Text = "Avaliable commands:\n/start \n/status - current status of Bot.\n/subscribe - subscribe for price alerts.\n/unsub - unsubscribe from alerts.\n/help"
		case "subscribe":
			mgr.Add(chatID)
			msg.Text = "✅You have succesfully subscribed for CS2 pricing alerts!✅\nNow this Bot will send You alerts in case if any CS2 items are getting boosted or their price is dropping."
			log.Printf("New sub: %d", update.Message.Chat.ID)
		case "unsub":
			mgr.Remove(chatID)
			msg.Text = "You have succesfully unsubscribed."
			log.Printf("Unsub: %d", chatID)
		default:
			msg.Text = "Not a command. Use /help to see the list of avaliable commands."
		}

		if _, err := bot.Send(msg); err != nil {
			log.Printf("Error: %v", err)
		}
	}

}
