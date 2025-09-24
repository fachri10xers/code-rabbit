# auth

Auth is package for handling multiple authentication

## Setup

### Setup from code repository

- Clone the repository 
``` 
git clone git@github.com:10xers-test/auth.git 
```

- Install depedencies
```
go get
```

- Create `config.yml` file from `config.yml.template` and fill it

- build the binary app
```
go build -o auth-app
```

- Running the server
```
./auth-app
```

- Register the App API path to load balancer

Notes: 
- Make sure you have access to code repository

### Setup from docker image

- Create `config.yml` file from `config.yml.template` and fill it

- Create `docker-compose.yml` file from `docker-compose.yml.example`

- Running the server using command
```
docker compose up -d
```

Notes: 
- Make sure you have access to image registry
- Docs for getting the access [Create and manage access tokens](https://docs.docker.com/docker-hub/access-tokens/)

## Available API PATH

### Email & Password Auth

| API Path | Method | Secure | Description |
| --- | --- | --- | --- |
| `/email/invite` | POST | False | Register new email with auto generate password and send authentication link |
| `/email/create` | POST | False | Register new email & password authentication |
| `/email/register` | POST | False | Register new email & password authentication, and send new otp to email |
| `/email/verify` | POST | True | Verify OTP for email activation |
| `/email/verify-otp` | POST | False | Verify OTP for general purpose |
| `/email/login` | POST | False | Generate `auth-token` from email & password |
| `/email/resend` | POST | False | Generate otp and send to user email |
| `/email/password` | PUT | True | update password for authenticated auth |

### Firebase Auth

| API Path | Method | Secure | Description |
| --- | --- | --- | --- |
| `/firebase/login` | POST | False | Generate `auth-token` from `firebase-token` |

### Shopify Auth

| API Path | Method | Secure | Description |
| --- | --- | --- | --- |
| `/shopify/register` | POST | False | API callback after store install the app |
| `/shopify/login` | POST | False | Generate `auth-token` from `shopify-token` |
| `/shopify` | GET | False | Chacking store is authorized & generate `auth-url` if store is unauthorized |

### General

| API Path | Method | Secure | Description |
| --- | --- | --- | --- |
| `/ping` | GET | False | App health check |
| `/auth` | GET | True | Get Auth Details from `auth-token` |
| `/auth` | DELETE | True | Delete account from `auth-token` |
| `/auth` | PUT | True | update auth detail |
| `/members` | DELETE | False | Delete account given `email` |

## Webhooks

Webhhook is a callback you can use to trigger specific events.
Your webhook acknowledges that it received data by sending a 200 OK response. Any response outside of the 200 range, including 3XX HTTP redirection codes, indicates that you didn't receive the webhook.
All triggered webhook saved in db

| Topic | Method | Description |
| --- | --- | --- |
| created-auth | POST | Webhhok triggered after creating new auth |

### `created-auth`

- Request Body

```json
{
    "uid": "5dae69eb-b873-4ee2-96ad-6b0c3d93c259",
    "email": "fachri@10xers.co",
    "email_auth": {
        "username": "fachri",
        "is_email_verified": true
    },
    "firebase_auth": {
        "firebase_uid": "<<firebase_uid>>",
        "display_name": "<<display_name>>",
        "phone_number": "<<phone_number>>",
        "photo_url": "<<photo_url>>",
        "provider_id": "<<provider_id>>"
    },
    "shopify_auth": {
        "access_token": "<<access_token>>",
        "shopify_id": "<<shopify_id>>",
        "name": "<<name>>",
        "shop_owner": "<<shop_owner>>",
        "customer_email": "<<customer_email>>",
        "address1": "<<address1>>",
        "address2": "<<address2>>",
        "city": "<<city>>",
        "country": "<<country>>",
        "country_code": "<<country_code>>",
        "country_name": "<<country_name>>",
        "currency": "<<currency>>",
        "domain": "<<domain>>",
        "latitude": "<<latitude>>",
        "longitude": "<<longitude>>",
        "phone": "<<phone>>",
        "province": "<<province>>",
        "province_code": "<<province_code>>",
        "zip": "<<zip>>",
        "money_format": "<<money_format>>",
        "money_with_currency_format": "<<money_with_currency_format>>",
        "weight_unit": "<<weight_unit>>",
        "my_shopify_domain": "<<my_shopify_domain>>",
        "plan_name": "<<plan_name>>",
        "plan_display_name": "<<plan_display_name>>",
        "password_enabled": "<<password_enabled>>",
        "primary_locale": "<<primary_locale>>",
        "primary_location_id": "<<primary_location_id>>",
        "timezone": "<<timezone>>",
        "iana_timezone": "<<iana_timezone>>",
        "force_ssl": "<<force_ssl>>",
        "tax_shipping": "<<tax_shipping>>",
        "taxes_included": "<<taxes_included>>",
        "has_storefront": "<<has_storefront>>",
        "has_discounts": "<<has_discounts>>",
        "has_giftcards": "<<has_giftcards>>",
        "setup_require": "<<setup_require>>",
        "county_taxes": "<<county_taxes>>",
        "checkout_api_supported": "<<checkout_api_supported>>",
        "source": "<<source>>",
        "google_apps_domain": "<<google_apps_domain>>",
        "google_apps_login_enabled": "<<google_apps_login_enabled>>",
        "money_in_emails_format": "<<money_in_emails_format>>",
        "money_with_currency_in_emails_format": "<<money_with_currency_in_emails_format>>",
        "eligible_for_payments": "<<eligible_for_payments>>",
        "requires_extra_payments_agreement": "<<requires_extra_payments_agreement>>",
        "pre_launch_enabled": "<<pre_launch_enabled>>"
    }
}
```

## API References

### `/email/invite`

- Request body

```json
{
    "email": "fachri@10xers.co", // optional
    "username": "fachri", // optional
    "auth_link": "https://auth-link" // optional
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00",
    "is_email_verified": false,
    "uid": 21983210831
}
```

### `/email/create`

- Request body

```json
{
    "username": "fachri",
    "email": "fachri@10xers.co",
    "password": "password"
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00",
    "is_email_verified": false,
    "uid": 21983210831
}
```

### `/email/register`

- Request body

```json
{
    "username": "fachri",
    "email": "fachri@10xers.co",
    "password": "password"
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00",
    "is_email_verified": false,
    "uid": 21983210831
}
```

### `/email/verify`

- Request header

```json
{
    "auth-token": "{{auth-token}}"
}
```

- Request body

```json
{
    "otp": "001586",
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00",
    "is_email_verified": "{{true/false}}"
}
```

### `/email/verify-otp`

- Request body

```json
{
    "otp": "001586",
    "email": "fachri@10xers.co"
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00",
    "is_email_verified": "{{true/false}}"
}
```

### `/email/login`

- Request body

```json
{
    "email": "fachri@10xers.co",
    "password": "password"
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00",
    "is_email_verified": "{{true/false}}"
}
```

### `/email/resend`

- Request body

```json
{
    "email": "fachri@10xers.co",
}
```

- Response Body
```json
{
    "message": "OTP sent to your email",
    "success_code": 200
}
```

### `/email/password`

- Request header

```json
{
    "auth-token": "{{auth-token}}"
}
```

- Request body

```json
{
    "password": "new password",
}
```

- Response Body
```json
{
    "message": "password updated",
    "success_code": 200
}
```

### `/firebase/login`

- Request header

```json
{
    "auth-token": "{{firebase-token}}"
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00"
}
```

### `/shopify/login`

- Request header

```json
{
    "Authorization": "Bearer {{shopify-token}}"
}
```

- Response Body
```json
{
    "auth_token": "rgfik8bw428oBjyrWpV2CGhN/1M6H0m89Jkqc0fyTMjkze+kT9XdnwjnhDayFgi7lmcN6vaF/8HKRwqyyvfivwJE2m5VhauceD/y90s28g==",
    "expiry": "2023-08-12T09:48:25.4329097+08:00"
}
```

### `/shopify`

- Request Query

```json
{
    "shop": "{{shopify-shop-domain}}"
}
```

- Response Body
```json
{
    "authorized_url": "{{shopify-url-for-install-the-app}}",
    "is_authorized": true/false
}
```

### `/ping`

- Response Body
```json
{
    "status": "secure alive: v1.0.0"
}
```

### `/auth`

- Response Body
```json
{
    "uid": "5dae69eb-b873-4ee2-96ad-6b0c3d93c259",
    "email": "fachri@10xers.co",
    "email_auth": {
        "username": "fachri",
        "is_email_verified": true
    },
    "firebase_auth": {
        "firebase_uid": "<<firebase_uid>>",
        "display_name": "<<display_name>>",
        "phone_number": "<<phone_number>>",
        "photo_url": "<<photo_url>>",
        "provider_id": "<<provider_id>>"
    },
    "shopify_auth": {
        "access_token": "<<access_token>>",
        "shopify_id": "<<shopify_id>>",
        "name": "<<name>>",
        "shop_owner": "<<shop_owner>>",
        "customer_email": "<<customer_email>>",
        "address1": "<<address1>>",
        "address2": "<<address2>>",
        "city": "<<city>>",
        "country": "<<country>>",
        "country_code": "<<country_code>>",
        "country_name": "<<country_name>>",
        "currency": "<<currency>>",
        "domain": "<<domain>>",
        "latitude": "<<latitude>>",
        "longitude": "<<longitude>>",
        "phone": "<<phone>>",
        "province": "<<province>>",
        "province_code": "<<province_code>>",
        "zip": "<<zip>>",
        "money_format": "<<money_format>>",
        "money_with_currency_format": "<<money_with_currency_format>>",
        "weight_unit": "<<weight_unit>>",
        "my_shopify_domain": "<<my_shopify_domain>>",
        "plan_name": "<<plan_name>>",
        "plan_display_name": "<<plan_display_name>>",
        "password_enabled": "<<password_enabled>>",
        "primary_locale": "<<primary_locale>>",
        "primary_location_id": "<<primary_location_id>>",
        "timezone": "<<timezone>>",
        "iana_timezone": "<<iana_timezone>>",
        "force_ssl": "<<force_ssl>>",
        "tax_shipping": "<<tax_shipping>>",
        "taxes_included": "<<taxes_included>>",
        "has_storefront": "<<has_storefront>>",
        "has_discounts": "<<has_discounts>>",
        "has_giftcards": "<<has_giftcards>>",
        "setup_require": "<<setup_require>>",
        "county_taxes": "<<county_taxes>>",
        "checkout_api_supported": "<<checkout_api_supported>>",
        "source": "<<source>>",
        "google_apps_domain": "<<google_apps_domain>>",
        "google_apps_login_enabled": "<<google_apps_login_enabled>>",
        "money_in_emails_format": "<<money_in_emails_format>>",
        "money_with_currency_in_emails_format": "<<money_with_currency_in_emails_format>>",
        "eligible_for_payments": "<<eligible_for_payments>>",
        "requires_extra_payments_agreement": "<<requires_extra_payments_agreement>>",
        "pre_launch_enabled": "<<pre_launch_enabled>>"
    }
}
```

### `/auth` (delete account)

- Request header

```json
{
    "auth-token": "{{auth-token}}"
}
```

- Response Body
```json
{
    "message": "account deleted",
    "success_code": 200
}
```

### `/auth/members` (delete another account)

- Request body

```json
{
    "email": "email@test.com",
}
```

- Response Body
```json
{
    "message": "account deleted",
    "success_code": 200
}
```

### `/auth` (update account)

- Request header

```json
{
    "auth-token": "{{auth-token}}"
}
```

- Request body

```json
{
    "email": "new@mail.com",
    "password": "newpassword",
}
```

- Response Body
```json
{
    "message": "account updated",
    "success_code": 200
}
```