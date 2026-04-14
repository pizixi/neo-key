"use client";

import { use, useEffect, useMemo, useState } from "react";
import { usePathname } from "next/navigation";
import { Package } from "lucide-react";
import { ProductActions } from "./product-actions";
import { ProductBreadcrumb } from "./product-breadcrumb";
import { ProductDescription } from "./product-description";
import { ScrollToTop } from "./scroll-to-top";
import type { PaymentChannelItem, ProductDetail } from "@/types";
import { NotFound } from "@/app/not-found";
import { paymentApi, productApi, withMockFallback } from "@/services/api";
import { resolveRuntimePathParam } from "@/lib/static-route";

export function ProductDetailPageClient({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id: routeId } = use(params);
  const pathname = usePathname();
  const productId = resolveRuntimePathParam(routeId, pathname, "/product");
  const [product, setProduct] = useState<ProductDetail | null>(null);
  const [channels, setChannels] = useState<PaymentChannelItem[]>([]);
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    if (!productId) {
      return;
    }

    let cancelled = false;
    setLoaded(false);

    async function fetchPageData() {
      try {
        const [productData, channelData] = await Promise.all([
          productApi.getDetail(productId),
          withMockFallback(
            () => paymentApi.getChannels(),
            () => [] as PaymentChannelItem[],
          ),
        ]);

        if (cancelled) {
          return;
        }

        setProduct(productData);
        setChannels(channelData);
        document.title = `${productData.title} | Neo Key`;
      } catch {
        if (cancelled) {
          return;
        }
        setProduct(null);
        setChannels([]);
        document.title = "Not Found | Neo Key";
      } finally {
        if (!cancelled) {
          setLoaded(true);
        }
      }
    }

    fetchPageData();
    return () => {
      cancelled = true;
    };
  }, [productId]);

  const baseUrl = process.env.NEXT_PUBLIC_BASE_URL || "http://localhost:3000";
  const inStock =
    (product?.specs?.[0]?.stock_available ?? product?.stock_available ?? 0) > 0;

  const breadcrumbLd = useMemo(() => {
    if (!product) {
      return null;
    }

    return {
      "@context": "https://schema.org",
      "@type": "BreadcrumbList",
      itemListElement: [
        { "@type": "ListItem", position: 1, name: "首页", item: baseUrl },
        ...(product.category_name
          ? [{ "@type": "ListItem", position: 2, name: product.category_name }]
          : []),
        {
          "@type": "ListItem",
          position: product.category_name ? 3 : 2,
          name: product.title,
        },
      ],
    };
  }, [baseUrl, product]);

  const jsonLd = useMemo(() => {
    if (!product) {
      return null;
    }

    return {
      "@context": "https://schema.org",
      "@type": "Product",
      name: product.title,
      description: product.description || product.title,
      ...(product.cover_url ? { image: product.cover_url } : {}),
      offers: {
        "@type": "Offer",
        price: product.base_price,
        priceCurrency: product.currency || "CNY",
        availability: inStock
          ? "https://schema.org/InStock"
          : "https://schema.org/OutOfStock",
      },
    };
  }, [inStock, product]);

  if (!loaded) {
    return null;
  }

  if (!product) {
    return <NotFound />;
  }

  return (
    <div className="flex flex-col gap-4">
      {jsonLd && (
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
        />
      )}
      {breadcrumbLd && (
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(breadcrumbLd) }}
        />
      )}

      <ProductBreadcrumb title={product.title} />

      <div className="grid gap-6 lg:grid-cols-5">
        <div className="lg:col-span-2">
          <div className="relative aspect-square overflow-hidden rounded-lg border border-border bg-muted">
            {product.cover_url ? (
              <img
                src={product.cover_url}
                alt={product.title}
                className="h-full w-full object-cover"
              />
            ) : (
              <div className="flex h-full w-full items-center justify-center">
                <Package className="h-20 w-20 text-muted-foreground/20" />
              </div>
            )}
          </div>
        </div>

        <div className="lg:col-span-3">
          <ProductActions product={product} channels={channels} />
        </div>
      </div>

      <ProductDescription product={product} />
      <ScrollToTop />
    </div>
  );
}
