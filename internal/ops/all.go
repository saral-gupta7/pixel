package ops

var All = []*Op{webOp, convertOp, resizeOp, compressOp, cropOp, rotateOp, stripOp, faviconOp, gridOp, infoOp}

var qualities = []string{"balanced", "high", "small"}

var infoOp = &Op{Name: "info", Desc: "dimensions, format, camera, location", Single: true, Inspect: true}
