package core

// After mengembalikan salinan semua block setelah nomor tertentu.
func (c *Chain) After(index uint64) []Block {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if index >= uint64(len(c.Blocks)-1) {
		return nil
	}
	return append([]Block(nil), c.Blocks[index+1:]...)
}
