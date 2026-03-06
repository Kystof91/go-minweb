// Package web provides a minimal web layer for Go on top of net/http.
//
// It includes: routing with path params (:id), Route and Group; middleware (Use)
// and built-in RequestIDMiddleware, Logger, Recoverer, Timeout; request context
// (RequestID, User, Values); struct-tag validation and BindJSON for request body.
// No external dependencies. Compatible with http.Handler.
//
// Example:
//
//	r := web.NewRouter()
//	r.Use(web.RequestIDMiddleware, web.Logger, web.Recoverer)
//	r.GetFunc("/users/:id", func(w http.ResponseWriter, r *http.Request) {
//	    id := web.Param(r, "id")
//	    // ...
//	})
//	http.ListenAndServe(":8080", r)
package web
