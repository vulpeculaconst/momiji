import "./Icon.css";
import type { SVGProps } from "react";
import AlertIcon from "../../icons/alert.svg?react";
import ArrowLeftIcon from "../../icons/arrow-left.svg?react";
import ArrowRightIcon from "../../icons/arrow-right.svg?react";
import BookOpenIcon from "../../icons/book-open.svg?react";
import CheckIcon from "../../icons/check.svg?react";
import ChevronDownIcon from "../../icons/chevron-down.svg?react";
import CloseIcon from "../../icons/close.svg?react";
import DbIcon from "../../icons/db.svg?react";
import ExternalLinkIcon from "../../icons/external-link.svg?react";
import HomeIcon from "../../icons/home.svg?react";
import LayersIcon from "../../icons/layers.svg?react";
import LayoutGridIcon from "../../icons/layout-grid.svg?react";
import LeafIcon from "../../icons/leaf.svg?react";
import ListIcon from "../../icons/list.svg?react";
import MomijiMarkIcon from "../../icons/momiji-mark.svg?react";
import MoonIcon from "../../icons/moon.svg?react";
import RikushoBorrowingIcon from "../../icons/rikusho-borrowing.svg?react";
import RikushoCompoundIcon from "../../icons/rikusho-compound.svg?react";
import RikushoDerivativeIcon from "../../icons/rikusho-derivative.svg?react";
import RikushoIdeographIcon from "../../icons/rikusho-ideograph.svg?react";
import RikushoPhoneticIcon from "../../icons/rikusho-phonetic.svg?react";
import RikushoPictographIcon from "../../icons/rikusho-pictograph.svg?react";
import SearchIcon from "../../icons/search.svg?react";
import SlidersIcon from "../../icons/sliders.svg?react";
import SunIcon from "../../icons/sun.svg?react";
import TrashIcon from "../../icons/trash.svg?react";

const ICONS = {
  alert: AlertIcon,
  "arrow-left": ArrowLeftIcon,
  "arrow-right": ArrowRightIcon,
  "book-open": BookOpenIcon,
  check: CheckIcon,
  "chevron-down": ChevronDownIcon,
  close: CloseIcon,
  db: DbIcon,
  "external-link": ExternalLinkIcon,
  home: HomeIcon,
  layers: LayersIcon,
  "layout-grid": LayoutGridIcon,
  leaf: LeafIcon,
  list: ListIcon,
  "momiji-mark": MomijiMarkIcon,
  moon: MoonIcon,
  "rikusho-borrowing": RikushoBorrowingIcon,
  "rikusho-compound": RikushoCompoundIcon,
  "rikusho-derivative": RikushoDerivativeIcon,
  "rikusho-ideograph": RikushoIdeographIcon,
  "rikusho-phonetic": RikushoPhoneticIcon,
  "rikusho-pictograph": RikushoPictographIcon,
  search: SearchIcon,
  sliders: SlidersIcon,
  sun: SunIcon,
  trash: TrashIcon,
} as const;

export type IconName = keyof typeof ICONS;

export interface IconProps extends SVGProps<SVGSVGElement> {
  name: IconName;
  label?: string;
}

export function Icon({ name, label, className, ...props }: IconProps) {
  const SvgComponent = ICONS[name];
  return (
    <SvgComponent
      className={className ? `icon ${className}` : "icon"}
      aria-hidden={label ? undefined : true}
      aria-label={label}
      role={label ? "img" : undefined}
      focusable="false"
      {...props}
    />
  );
}
