# Telegram authenticator

The telegram authenticator is a simple go package that allows you to authenticate users using Telegram bot.

## How to use the authenticator

To use the authenticator, you need to create a Telegram bot and get the bot token. Then you can use the authenticator to authenticate users using the bot token and the telegram username of the user. There is next steps to authenticate user:

- First time User should type `/start` command to Telegram bot
- User select its `telegram username` in web or application form
- Username sends to `teleauth` server by POST request
- Teleauth server sends usernames chat_id to `Telegram bot`
- Telegram bot sends `authentification code` to users telegram chat
- User enters `authentification code` in web or application form
- Authentification code sends to `teleauth` server by POST request
- Teleauth server `checks authentification code` and returns success and token if code is valid

## Teleauth admin application

There is admin panel application for teleauth server. You can use it to manage users. Set your teleauth server url in config.json and run `go run ./cmd/client` from main project directory.

## Teleauth server application

There is teleauth server application with default teleauth server. You can use it to authenticate users. Set your telegram bot token in config.json and run `go run ./cmd/server` from main project directory.

## License

[BSD](LICENSE)