// funcInliner is the function inliner remodeler.
//
// This will create a copy of a function that is called from a block,
// change the variables in that copy to match the parameters of the call,
// then replace the call with the copy.
//
// Functions have to be determined to be able to be inlined before this
// remodeler. The inline-able functions typically should be a single block
// for something like an accessor (getter / setter) but may be multiple blocks
// if the function is not automatically picked to be inlined but a directive
// indicating it should be inlined was attached to the function.
package funcInliner

// TODO: Implement
