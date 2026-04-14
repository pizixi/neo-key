"use client";

import { useEffect, useState } from "react";
import { HomeContent } from "./home-content";
import type {
  Category,
  ProductCard as ProductCardType,
  SiteConfig,
} from "@/types";
import { productApi, siteApi, withMockFallback } from "@/services/api";
import { mockSiteConfig } from "@/lib/mock-data";
import { useSiteConfig } from "@/lib/context";

export function HomePageClient() {
  const { config: contextConfig } = useSiteConfig();
  const [products, setProducts] = useState<ProductCardType[] | null>(null);
  const [categories, setCategories] = useState<Category[] | null>(null);
  const [pageConfig, setPageConfig] = useState<SiteConfig | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function fetchPageData() {
      try {
        const [productsData, categoryData, configData] = await Promise.all([
          withMockFallback(
            () => productApi.getList({ page: 1, page_size: 100 }),
            () => ({
              list: [] as ProductCardType[],
              pagination: { page: 1, page_size: 100, total: 0 },
            }),
          ),
          withMockFallback(
            () => productApi.getCategories(),
            () => [] as Category[],
          ),
          withMockFallback(
            () => siteApi.getConfig(),
            () => mockSiteConfig,
          ),
        ]);

        if (cancelled) {
          return;
        }

        setProducts(productsData.list);
        setCategories(categoryData);
        setPageConfig(configData);
      } catch {
        if (cancelled) {
          return;
        }
        setProducts([]);
        setCategories([]);
        setPageConfig(mockSiteConfig);
      }
    }

    fetchPageData();
    return () => {
      cancelled = true;
    };
  }, []);

  const effectiveConfig = pageConfig || contextConfig;

  const jsonLd = {
    "@context": "https://schema.org",
    "@type": "WebSite",
    name: effectiveConfig?.site_name || "Neo Key",
    description:
      effectiveConfig?.site_description || effectiveConfig?.site_slogan || "",
  };

  if (!products || !categories) {
    return null;
  }

  return (
    <>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
      />
      <HomeContent
        products={products}
        categories={categories}
        siteSlogan={effectiveConfig?.site_slogan || ""}
        siteDescription={effectiveConfig?.site_description || ""}
      />
    </>
  );
}
