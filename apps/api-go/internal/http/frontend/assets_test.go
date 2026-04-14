package frontend

import (
	"reflect"
	"testing"
)

func TestExpandedRSCFileCandidates(t *testing.T) {
	tests := []struct {
		path string
		want []string
	}{
		{
			path: "/order/query/__next.!KHN0b3JlKQ.order.query.__PAGE__.txt",
			want: []string{"order/query/__next.!KHN0b3JlKQ/order/query/__PAGE__.txt"},
		},
		{
			path: "/cart/__next.!KHN0b3JlKQ.cart.txt",
			want: []string{"cart/__next.!KHN0b3JlKQ/cart.txt"},
		},
		{
			path: "/admin/products/__next.admin.products.txt",
			want: []string{"admin/products/__next.admin/products.txt"},
		},
		{
			path: "/order/query/__next._tree.txt",
			want: nil,
		},
	}

	for _, tt := range tests {
		got := expandedRSCFileCandidates(tt.path)
		if !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("expandedRSCFileCandidates(%q) = %#v, want %#v", tt.path, got, tt.want)
		}
	}
}

func TestReplaceDynamicSegmentWithPlaceholder(t *testing.T) {
	tests := []struct {
		path string
		want string
		ok   bool
	}{
		{
			path: "/product/123",
			want: "/product/__route__",
			ok:   true,
		},
		{
			path: "/product/123/__next.!KHN0b3JlKQ.product.$d$id.__PAGE__.txt",
			want: "/product/__route__/__next.!KHN0b3JlKQ.product.$d$id.__PAGE__.txt",
			ok:   true,
		},
		{
			path: "/pay/order-1/__next.!KHN0b3JlKQ.pay.$d$orderId.txt",
			want: "/pay/__route__/__next.!KHN0b3JlKQ.pay.$d$orderId.txt",
			ok:   true,
		},
		{
			path: "/order/query",
			want: "",
			ok:   false,
		},
	}

	for _, tt := range tests {
		got, ok := replaceDynamicSegmentWithPlaceholder(tt.path)
		if ok != tt.ok || got != tt.want {
			t.Fatalf("replaceDynamicSegmentWithPlaceholder(%q) = (%q, %v), want (%q, %v)", tt.path, got, ok, tt.want, tt.ok)
		}
	}
}
