/*
Copyright 2019 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package util

import (
	"sort"
	"strconv"
	"strings"

	discovery "k8s.io/api/discovery/v1"
)

// endpointHash identifies an endpoint by its addresses, hostname and target
// namespace/name so changes to topology or conditions can be made in place.
type endpointHash string

func hashEndpoint(endpoint *discovery.Endpoint) endpointHash {
	var hostname, namespace, name string
	if endpoint.Hostname != nil {
		hostname = *endpoint.Hostname
	}
	if endpoint.TargetRef != nil {
		namespace = endpoint.TargetRef.Namespace
		name = endpoint.TargetRef.Name
	}

	// The map already hashes strings. Length-prefix each field to keep the
	// key unambiguous even when a value contains separators (e.g. IPv6).
	var key strings.Builder
	if len(endpoint.Addresses) == 1 {
		// Allow three bytes per length prefix for the common single-address case.
		key.Grow(len(hostname) + len(namespace) + len(name) + len(endpoint.Addresses[0]) + 4*3)
	}
	writeField := func(s string) {
		key.WriteString(strconv.Itoa(len(s)))
		key.WriteByte(':')
		key.WriteString(s)
	}
	writeField(hostname)
	writeField(namespace)
	writeField(name)
	if endpoint.Addresses == nil {
		key.WriteByte('-')
	}
	sort.Strings(endpoint.Addresses)
	for _, address := range endpoint.Addresses {
		writeField(address)
	}
	return endpointHash(key.String())
}

// EndpointSet provides simple methods for comparing sets of Endpoints.
type EndpointSet map[endpointHash]*discovery.Endpoint

// Insert adds items to the set.
func (s EndpointSet) Insert(items ...*discovery.Endpoint) EndpointSet {
	for _, item := range items {
		s[hashEndpoint(item)] = item
	}
	return s
}

// Delete removes all items from the set.
func (s EndpointSet) Delete(items ...*discovery.Endpoint) EndpointSet {
	for _, item := range items {
		delete(s, hashEndpoint(item))
	}
	return s
}

// Has returns true if and only if item is contained in the set.
func (s EndpointSet) Has(item *discovery.Endpoint) bool {
	_, contained := s[hashEndpoint(item)]
	return contained
}

// Returns an endpoint matching the hash if contained in the set.
func (s EndpointSet) Get(item *discovery.Endpoint) *discovery.Endpoint {
	return s[hashEndpoint(item)]
}

// UnsortedList returns the slice with contents in random order.
func (s EndpointSet) UnsortedList() []*discovery.Endpoint {
	endpoints := make([]*discovery.Endpoint, 0, len(s))
	for _, endpoint := range s {
		endpoints = append(endpoints, endpoint)
	}
	return endpoints
}

// Returns a single element from the set.
func (s EndpointSet) PopAny() (*discovery.Endpoint, bool) {
	for _, endpoint := range s {
		s.Delete(endpoint)
		return endpoint, true
	}
	return nil, false
}

// Len returns the size of the set.
func (s EndpointSet) Len() int {
	return len(s)
}
