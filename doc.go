// Package container provides generic containers that know no layout. It builds on
// github.com/gravitton/geometry for the points and sizes an array speaks.
//
// # Types
//
//   - [Array] is a table of values, one for every index of a size in columns and rows, stored
//     row by row. It is a handle: a copy shares its values.
//   - [Set] is an immutable set held in the order of its elements' Compare method, which alone
//     decides that two elements are the same. [SetOf] copies the elements it is given; [SetFrom]
//     takes the slice as its own.
//   - [Deque] is a double-ended queue on a ring that grows by doubling, pushed to and popped from
//     either end in constant time. Unlike the others it changes in place and is used through a
//     pointer; go vet reports a copy.
//
// # Rules
//
// A [Set] never changes: every operation returns a set, and one that would equal a side is that
// side. The one way to change a set is a write to the slice given to [SetFrom].
//
// Compare must be a total order, and the same each time it is asked; on any other the answers of
// a set are undefined. Elements that compare the same are one element: where both sets hold it,
// a result may hold the one of either set.
//
// The zero value of every container is the empty one, ready to use.
//
// # Snapshots
//
// [Array.Snapshot] and [Deque.Snapshot] pass the state of a container to a function, a pointer to
// one value at a time in a fixed order, to hash it, capture it, or restore a capture into it
// before the function returns, a slice with its length. Each is plain data or a slice of plain
// data: booleans, numbers, and arrays and structs of them, with no pointer, slice, string, map,
// interface, channel or function within. The function may panic for an element type that is not
// plain data.
//
// # Allocations
//
// A push to a [Deque] allocates only where its ring is full, a ring of twice the length, and
// [Deque.Clear] keeps the ring. A slice or set result is allocated once, at its final size, and
// each slice result has an Append form that allocates nothing once the caller's slice has room.
// [SetOf] allocates once, for its copy of the elements, and [SetFrom] nothing. A read, a write and
// a test allocate nothing; [Array.Data] is a read, the array's own storage rather than a result.
//
// # Panics
//
// A degenerate value gets an answer; an argument with no meaning gets a panic, whose value is an
// error:
//
//   - [Arr] for a negative width or height, or a size of more values than an int counts.
//   - [Array.Get] and [Array.Set] for an index outside the array, [Set.At] for an index outside
//     the set, and [Deque.At] for an index outside the deque.
package container
