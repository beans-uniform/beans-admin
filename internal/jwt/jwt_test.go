package jwt

// func Test_JWT(t *testing.T) {
// 	manager := NewManager(config.NewJWTConfig())
// 	token, err := manager.GenerateUserToken("1234567890", "test")
// 	if err != nil {
// 		t.Fatalf("failed to generate access token: %v", err)
// 	}
// 	t.Logf("access token: %s", token)

// 	claims, err := manager.ValidateAccessToken(token)
// 	if err != nil {
// 		t.Fatalf("failed to validate access token: %v", err)
// 	}
// 	t.Logf("claims: %+v", claims)
// }

// func Test_ValidateToken(t *testing.T) {
// 	manager := NewManager(config.NewJWTConfig())
// 	tokenStr := "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJ1c2VyX2lkIjoiMjkyIiwidXNlcl90eXBlIjoicmVndWxhciIsInRva2VuX3R5cGUiOiJhY2Nlc3MiLCJqdGkiOiIzOTh2b1JkNENzcmRpbS1XIiwic2NvcGUiOlsiZmlsZTpyZWFkIiwiZmlsZTp3cml0ZSIsImZpbGU6ZGVsZXRlIl0sImV4cCI6MTc1NjkwODA5OSwiaXNzIjoiYWdlbnQtc3R1ZGlvIiwiaWF0IjoxNzU2ODIxNjk5fQ.eB0sq3pPa6F1y9JZwSxK0iwiA1UoiJ96JWuf6AafiV8"
// 	// tokenStr := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMTIzNDU2Nzg5MCIsInVzZXJuYW1lIjoidGVzdCIsInVzZXJfdHlwZSI6InJlZ3VsYXIiLCJ0b2tlbl90eXBlIjoiYWNjZXNzIiwianRpIjoiYzI0MjIzZTYyYjJiZDIzZDNlNGVlZjFiZjcwYTk1MzQiLCJzY29wZSI6WyJmaWxlOnJlYWQiLCJmaWxlOndyaXRlIiwiZmlsZTpkZWxldGUiXSwiaXNzIjoiYWdlbnQtc3RvcmFnZS1nIiwic3ViIjoiMTIzNDU2Nzg5MCIsImF1ZCI6WyJhZ2VudC1zdG9yYWdlLWciXSwiZXhwIjoxNzU2OTA3MjA2LCJuYmYiOjE3NTY4MjA4MDYsImlhdCI6MTc1NjgyMDgwNn0.a82cukwEX8D0Lh-jD-2Y6LFO57RTc7pDmJ-yc-28OYI"
// 	claims, err := manager.ValidateUserToken(tokenStr)
// 	if err != nil {
// 		t.Fatalf("failed to generate access token: %v", err)
// 	}
// 	t.Logf("claims: %+v", claims)
// }
