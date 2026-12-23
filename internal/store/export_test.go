// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

package store

// HoldTurn gives tests outside this package what turn gives those inside: a
// held turn stands in for a hung write. Not part of the built broker.
func (s *SqlStore) HoldTurn() (release func(), err error) {
	_, release, err = s.turn()
	return release, err
}
