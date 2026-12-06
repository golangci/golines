package fixtures

import "net/http"

type Service interface {
	// The parameters fit on one line of their own.
	ClosePurchaseOrder(ctx context.Context, id int, version int, reason string, userID int) error

	// The parameters are too long for one line, so they go one per line.
	CreatePurchaseOrderFromSupplierQuote(ctx context.Context, supplierQuoteIdentifier string, requestedDeliveryDate time.Time, approvingManagerIdentifier int) error
}

// The parameters fit on one line of their own.
func ClosePurchaseOrder(ctx context.Context, id int, version int, reason string, userID int) error {
	return nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	// The arguments fit on one line of their own.
	helper.JSONResponse(w, http.StatusOK, map[string]string{"message": "Password reset successfully"})

	// The same, in an if statement's init.
	if err := c.service.ClosePurchaseOrder(r.Context(), id, req.Version, req.Reason, userID); err != nil {
		return
	}

	// The arguments are too long for one line, so they go one per line.
	helper.JSONResponse(w, http.StatusOK, map[string]string{"message": "Password reset successfully, and the user was told about it by email and by text message"})

	// A single argument is the same either way.
	helper.Log("a single argument that is long enough to push this line past the limit of 100 columns")

	// Only the outer call needs splitting.
	result := service.Compute(firstArgument, secondArgument, other.Call(thirdArgument, fourthArgument))

	// Nested calls: the outer arguments are too long for one line, the inner ones fit.
	response := service.Respond(w, http.StatusOK, other.Build(firstArgument, secondArgument, thirdArgument, fourthArgument, fifthArgument))

	// Lines within the limit are left alone.
	helper.JSONResponse(w, http.StatusOK, nil)

	// Chained calls are split on the dots, as without the option.
	builder.WithName("some name for the builder").WithDescription("a description for it").WithValue(3).Build()
}

func fallback() {
	// When the arguments fall back to one per line, the short calls among them stay whole.
	comparisonHash := argon2.IDKey([]byte(u.Password), salt, passConfig.time, passConfig.memory, passConfig.threads, passConfig.keyLength)

	// The same when the first argument is a call that is long in itself.
	return httperror.BadRequest(fmt.Sprintf("product %d: quantity must be more than zero", i+1), fmt.Errorf("invalid quantity"))
}

func handWrapped() {
	// Arguments already wrapped by hand, with the long line not the first one.
	if err := db.Get(&products[i].priceID,
		`SELECT id FROM product_price WHERE product_id = $1 ORDER BY id LIMIT 1`, res.ID); err != nil {
		return
	}

	// Comments between the arguments keep them one per line.
	helper.JSONResponse(w, // the writer
		http.StatusOK, map[string]string{"message": "Password reset successfully, and the user was told"})
}
