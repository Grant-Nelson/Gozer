// composureAnalysis will determine the composure (the range of values a
// variable is proven to have) for a package. This only does the analysis and
// assigns the composure to the variable definitions.
//
// This assumes that the variables are single assignment so that once a
// variable is assigned a composure it constant for the entire lifetime
// of that variable.
//
// See compiler/ir/composure/README.md for more information.
package composureAnalysis

// TODO: Implement
