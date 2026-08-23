package column

type colLiveView struct {
	src *Column
}

func liveCloneAlias(c *Column) *Column {
	view := colLiveView{src: c}
	return view.expose()
}

func (v colLiveView) expose() *Column {
	return v.src
}
