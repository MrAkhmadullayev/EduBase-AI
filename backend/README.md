# EduBase AI Backend

Bu repository EduBase AI uchun Go backend va MongoDB sxemalarini o'z ichiga oladi. Backend Clean Architecture bo'yicha ajratilgan: domain, usecase, repository portlari, HTTP delivery va infrastructure.

## Lokal sozlash

1. MongoDB lokal yoki masofaviy instance tayyor bo'lishi kerak.
2. Environment qiymatlarini kiriting:

```sh
export MONGO_URI="mongodb+srv://edubase:edubaseai@edubaseai.hlfkpqr.mongodb.net/edubase?appName=edubaseai"
export JWT_SECRET="kamida-32-belgili-maxfiy-jwt-secret"
export CONFIG_ENCRYPTION_KEY="$(openssl rand -base64 32)"
export SERVER_PORT="8080"
export CORS_ORIGINS="http://localhost:3000"
```

3. Dependencylarni yuklang va tekshiring:

```sh
go mod tidy
go test ./...
```

4. Admin yarating:

```sh
go run ./cmd/seed-admin --email admin@example.com --password "VeryStrongPassword123"
```

5. Backendni ishga tushiring:

```sh
go run ./cmd/api
```

## MongoDB koleksiyalari

- `users`: email, password hash, role (`Admin` yoki `User`), status va activity metadata.
- `chat_sessions`: har userga tegishli chat sessiyalari.
- `messages`: user/assistant/system xabarlari va token usage.
- `system_configs`: admin boshqaradigan AWS Bedrock configlari, AES-GCM bilan shifrlangan.
- `usage_events`: token sarfi va model usage statistikasi.

## Asosiy endpointlar

- `POST /api/v1/auth/login`
- `GET /api/v1/me`
- `GET /api/v1/chats`
- `POST /api/v1/chats`
- `GET /api/v1/chats/:id/messages`
- `DELETE /api/v1/chats/:id`
- `POST /api/v1/chats/:id/stream`
- `GET /api/v1/admin/configs`
- `PUT /api/v1/admin/configs`
- `GET /api/v1/admin/metrics`
- `GET /api/v1/admin/users`
- `POST /api/v1/admin/users`

## Admin AI config kiritish

Admin login qilgandan keyin `PUT /api/v1/admin/configs` orqali quyidagi kalitlarni MongoDB'ga saqlaydi:

```json
{
	"configs": [
		{
			"key": "aws_access_key_id",
			"value": "rotated-access-key-id",
			"isSecret": true
		},
		{
			"key": "aws_secret_access_key",
			"value": "rotated-secret-access-key",
			"isSecret": true
		},
		{ "key": "aws_region", "value": "us-east-1", "isSecret": false },
		{
			"key": "model_id",
			"value": "us.anthropic.claude-opus-4-6-v1",
			"isSecret": false
		},
		{ "key": "max_tokens", "value": "2048", "isSecret": false },
		{ "key": "temperature", "value": "0.7", "isSecret": false }
	]
}
```

AI keylar `.env`da saqlanmaydi. Ular MongoDB'da shifrlangan holda saqlanadi va faqat backend tomonidan stream paytida ochiladi.

## SSE format

`POST /api/v1/chats/:id/stream` request body:

```json
{ "content": "Savolim bor..." }
```

Response `text/event-stream`:

```text
event: message.delta
data: {"delta":"..."}

event: message.done
data: {"messageId":"...","usage":{"inputTokens":10,"outputTokens":40,"totalTokens":50}}
```
