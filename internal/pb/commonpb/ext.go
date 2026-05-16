package commonpb

// Error implements the error interface for BizError
func (e *BizError) Error() string {
	return e.GetMsg()
}
