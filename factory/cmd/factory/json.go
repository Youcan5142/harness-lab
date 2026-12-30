package main

import "encoding/json"

func jsonBytes(v any) ([]byte, error) { return json.MarshalIndent(v, "", "  ") }
