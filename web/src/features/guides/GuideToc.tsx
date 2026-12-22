import { type RefObject, useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { useLocation } from "react-router";
import { Icon } from "../../ui";
import type { GuideSectionMeta } from "./guidesRegistry";

export interface GuideTocProps {
  sections: readonly GuideSectionMeta[];
  contentRef?: RefObject<HTMLElement | null>;
}

/**
 * Responsive Table of Contents using IntersectionObserver scrollspy with
 * MutationObserver readiness tracking so lazy MDX headings attach and
 * initial hash deep-links scroll as soon as the article chunk mounts.
 */
export function GuideToc({ sections, contentRef }: GuideTocProps) {
  const { t } = useTranslation("guides");
  const { hash } = useLocation();
  const [activeId, setActiveId] = useState<string>(() => sections[0]?.id ?? "");
  const mobileDetailsRef = useRef<HTMLDetailsElement | null>(null);
  const scrolledHashRef = useRef<string>("");

  useEffect(() => {
    if (sections.length === 0 || typeof document === "undefined") {
      return;
    }

    let intersectionObserver: IntersectionObserver | null = null;
    let mutationObserver: MutationObserver | null = null;
    let observedTargets: HTMLElement[] = [];

    const hashId = hash.startsWith("#") ? hash.slice(1) : "";

    const attach = () => {
      const targets = sections
        .map((s) => document.getElementById(s.id))
        .filter((el): el is HTMLElement => el !== null);

      if (targets.length === 0) {
        return false;
      }

      if (hashId && scrolledHashRef.current !== hashId) {
        const hashTarget = targets.find((el) => el.id === hashId);
        if (hashTarget) {
          scrolledHashRef.current = hashId;
          setActiveId(hashId);
          if (typeof hashTarget.scrollIntoView === "function") {
            hashTarget.scrollIntoView({ block: "start" });
          }
        }
      }

      if (
        typeof IntersectionObserver !== "undefined" &&
        (targets.length !== observedTargets.length ||
          targets.some((el, idx) => el !== observedTargets[idx]))
      ) {
        intersectionObserver?.disconnect();
        observedTargets = targets;
        intersectionObserver = new IntersectionObserver(
          (entries) => {
            for (const entry of entries) {
              if (entry.isIntersecting) {
                setActiveId(entry.target.id);
                break;
              }
            }
          },
          { rootMargin: "-20% 0px -65% 0px", threshold: 0 },
        );

        for (const target of targets) {
          intersectionObserver.observe(target);
        }
      }

      return targets.length === sections.length;
    };

    const allReady = attach();
    if (!allReady && typeof MutationObserver !== "undefined") {
      const observeRoot = contentRef?.current ?? document.querySelector("article.guide-prose");
      if (observeRoot) {
        mutationObserver = new MutationObserver(() => {
          if (attach()) {
            mutationObserver?.disconnect();
            mutationObserver = null;
          }
        });
        mutationObserver.observe(observeRoot, { childList: true, subtree: true });
      }
    }

    return () => {
      intersectionObserver?.disconnect();
      mutationObserver?.disconnect();
    };
  }, [sections, contentRef, hash]);

  const handleMobileJump = (id: string) => {
    setActiveId(id);
    if (mobileDetailsRef.current) {
      mobileDetailsRef.current.open = false;
    }
  };

  if (sections.length === 0) {
    return null;
  }

  return (
    <>
      <details ref={mobileDetailsRef} className="guide-toc-mobile">
        <summary className="guide-toc-mobile-summary">
          <Icon name="chevron-down" className="icon-sm guide-toc-chevron" />
          <span>{t("toc.toggle_mobile")}</span>
        </summary>
        <nav className="guide-toc-mobile-nav" aria-label={t("toc.heading")}>
          <ol className="guide-toc-list">
            {sections.map((section) => {
              const isActive = activeId === section.id;
              return (
                <li key={section.id}>
                  <a
                    href={`#${section.id}`}
                    className={isActive ? "guide-toc-link target-current" : "guide-toc-link"}
                    aria-current={isActive ? "true" : undefined}
                    onClick={() => handleMobileJump(section.id)}
                  >
                    {t(section.labelKey)}
                  </a>
                </li>
              );
            })}
          </ol>
        </nav>
      </details>

      <aside className="guide-toc-aside">
        <nav className="guide-toc-rail" aria-label={t("toc.heading")}>
          <p className="field-kicker guide-toc-title">{t("toc.heading")}</p>
          <ol className="guide-toc-list">
            {sections.map((section) => {
              const isActive = activeId === section.id;
              return (
                <li key={section.id}>
                  <a
                    href={`#${section.id}`}
                    className={isActive ? "guide-toc-link target-current" : "guide-toc-link"}
                    aria-current={isActive ? "true" : undefined}
                    onClick={() => setActiveId(section.id)}
                  >
                    {t(section.labelKey)}
                  </a>
                </li>
              );
            })}
          </ol>
        </nav>
      </aside>
    </>
  );
}
