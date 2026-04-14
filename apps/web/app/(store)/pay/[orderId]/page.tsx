import { STATIC_EXPORT_ROUTE_PARAM } from "@/lib/static-route"
import { PaymentPageClient } from "./payment-page-client"

export function generateStaticParams() {
  return [{ orderId: STATIC_EXPORT_ROUTE_PARAM }]
}

export default function PaymentPage({ params }: { params: Promise<{ orderId: string }> }) {
  return <PaymentPageClient params={params} />
}
