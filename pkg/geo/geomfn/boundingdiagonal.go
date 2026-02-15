// Copyright 2020 The Cockroach Authors.
//
// Use of this software is governed by the CockroachDB Software License
// included in the /LICENSE file.

package geomfn

import (
	"github.com/cockroachdb/cockroach/pkg/geo"
	geom "github.com/twpayne/go-geom"
)

// BoundingDiagonal returns the bounding diagonal of a given Geometry.
func BoundingDiagonal(g geo.Geometry) (geo.Geometry, error) {
	// follow PostGIS behavior
	if g.Empty() {
		return g, nil
	}
	bbx := g.CartesianBoundingBox()
	if bbx == nil {
		return geo.Geometry{}, nil
	}
	ls := geom.NewLineStringFlat(geom.XY, []float64{bbx.Low.X, bbx.Low.Y, bbx.High.X, bbx.High.Y}).SetSRID(int(g.SRID()))
	return geo.MakeGeometryFromGeomT(ls)
}
