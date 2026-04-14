import type { Metadata } from "next"
import { STATIC_EXPORT_ROUTE_PARAM } from "@/lib/static-route"
import { ProductDetailPageClient } from "./product-detail-page-client"

export const metadata: Metadata = {
  title: "商品详情",
}

export function generateStaticParams() {
  return [{ id: STATIC_EXPORT_ROUTE_PARAM }]
}

export default function ProductDetailPage({ params }: { params: Promise<{ id: string }> }) {
  return <ProductDetailPageClient params={params} />
}
