// DCE (dead code eliminator) will only trim dead code from within a package.
// If anything in a package is exported, it will be considered alive, even
// if it is not used in the whole project. This is to allow packages to be
// reused for several different projects or between version of the same project
// assuming that the package and its dependencies haven't changed.
// Project level DCE can be done during linking or bundling via some other tool.
package dce
