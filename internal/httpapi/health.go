package httpapi

import "net/http"

func dependencyReady(_ *http.Request) bool { return true }
