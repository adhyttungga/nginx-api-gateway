NGINX API GATEWAY
===

### Installation

- Clone the project
- Run ``` cd nginx-api-gateway ```
- Run ``` ./scripts/start.sh ```
- curl api-gateway.local

Your services are now accessible through these URLs 
- api-gateway.local/service1
- api-gateway.local/service2

### Token Validation

```bash
curl --request GET \
  --url http://api-gateway.local/service1/ \
  --header 'Authorization: Bearer token'
```
If you don't pass the token or the wrong spelling of the token It will return 401

### Stop Container
- Run ``` ./scripts/stop.sh ```