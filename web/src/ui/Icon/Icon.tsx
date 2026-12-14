import "./Icon.css";
import type { SVGProps } from "react";
import AlertIcon from "../../icons/alert.svg?react";
import ArrowDownWideShortIcon from "../../icons/arrow-down-wide-short.svg?react";
import ArrowLeftIcon from "../../icons/arrow-left.svg?react";
import ArrowRightIcon from "../../icons/arrow-right.svg?react";
import ArrowUpNarrowWideIcon from "../../icons/arrow-up-narrow-wide.svg?react";
import BookOpenIcon from "../../icons/book-open.svg?react";
import BookWahonIcon from "../../icons/book-wahon.svg?react";
import BookmarkHankoIcon from "../../icons/bookmark-hanko.svg?react";
import BookmarkHankoEmptyIcon from "../../icons/bookmark-hanko-empty.svg?react";
import BookmarkHankoStampedIcon from "../../icons/bookmark-hanko-stamped.svg?react";
import BookmarkShioriIcon from "../../icons/bookmark-shiori.svg?react";
import BookmarkShubunIcon from "../../icons/bookmark-shubun.svg?react";
import CheckIcon from "../../icons/check.svg?react";
import ChevronDownIcon from "../../icons/chevron-down.svg?react";
import ChevronUpIcon from "../../icons/chevron-up.svg?react";
import CloseIcon from "../../icons/close.svg?react";
import CopyIcon from "../../icons/copy.svg?react";
import DbIcon from "../../icons/db.svg?react";
import ExternalLinkIcon from "../../icons/external-link.svg?react";
import EyeIcon from "../../icons/eye.svg?react";
import EyeOffIcon from "../../icons/eye-off.svg?react";
import GlobeIcon from "../../icons/globe.svg?react";
import GripVerticalIcon from "../../icons/grip-vertical.svg?react";
import HelpCircleIcon from "../../icons/help-circle.svg?react";
import HomeIcon from "../../icons/home.svg?react";
import KeyIcon from "../../icons/key.svg?react";
import LayersIcon from "../../icons/layers.svg?react";
import LayoutGridIcon from "../../icons/layout-grid.svg?react";
import LeafIcon from "../../icons/leaf.svg?react";
import LinkIcon from "../../icons/link.svg?react";
import ListIcon from "../../icons/list.svg?react";
import LockIcon from "../../icons/lock.svg?react";
import LogOutIcon from "../../icons/log-out.svg?react";
import MomijiMarkIcon from "../../icons/momiji-mark.svg?react";
import MoonIcon from "../../icons/moon.svg?react";
import MoreHorizontalIcon from "../../icons/more-horizontal.svg?react";
import PencilIcon from "../../icons/pencil.svg?react";
import PlusIcon from "../../icons/plus.svg?react";
import PositionAshiIcon from "../../icons/position-ashi.svg?react";
import PositionHenIcon from "../../icons/position-hen.svg?react";
import PositionInsideIcon from "../../icons/position-inside.svg?react";
import PositionKamaeIcon from "../../icons/position-kamae.svg?react";
import PositionKanmuriIcon from "../../icons/position-kanmuri.svg?react";
import PositionNyouIcon from "../../icons/position-nyou.svg?react";
import PositionStandaloneIcon from "../../icons/position-standalone.svg?react";
import PositionTareIcon from "../../icons/position-tare.svg?react";
import PositionTsukuriIcon from "../../icons/position-tsukuri.svg?react";
import RikushoBorrowingIcon from "../../icons/rikusho-borrowing.svg?react";
import RikushoCompoundIcon from "../../icons/rikusho-compound.svg?react";
import RikushoDerivativeIcon from "../../icons/rikusho-derivative.svg?react";
import RikushoIdeographIcon from "../../icons/rikusho-ideograph.svg?react";
import RikushoPhoneticIcon from "../../icons/rikusho-phonetic.svg?react";
import RikushoPictographIcon from "../../icons/rikusho-pictograph.svg?react";
import SearchIcon from "../../icons/search.svg?react";
import SettingsIcon from "../../icons/settings.svg?react";
import ShieldIcon from "../../icons/shield.svg?react";
import SlidersIcon from "../../icons/sliders.svg?react";
import SquircleFrameIcon from "../../icons/squircle-frame.svg?react";
import SunIcon from "../../icons/sun.svg?react";
import TrashIcon from "../../icons/trash.svg?react";
import UserIcon from "../../icons/user.svg?react";
import UsersIcon from "../../icons/users.svg?react";

const ICONS = {
  alert: AlertIcon,
  "arrow-left": ArrowLeftIcon,
  "arrow-right": ArrowRightIcon,
  "book-open": BookOpenIcon,
  "book-wahon": BookWahonIcon,
  "bookmark-hanko": BookmarkHankoIcon,
  "bookmark-hanko-empty": BookmarkHankoEmptyIcon,
  "bookmark-hanko-stamped": BookmarkHankoStampedIcon,
  "bookmark-shiori": BookmarkShioriIcon,
  "bookmark-shubun": BookmarkShubunIcon,
  check: CheckIcon,
  "chevron-down": ChevronDownIcon,
  "chevron-up": ChevronUpIcon,
  close: CloseIcon,
  copy: CopyIcon,
  db: DbIcon,
  "external-link": ExternalLinkIcon,
  eye: EyeIcon,
  "eye-off": EyeOffIcon,
  globe: GlobeIcon,
  "grip-vertical": GripVerticalIcon,
  "help-circle": HelpCircleIcon,
  home: HomeIcon,
  key: KeyIcon,
  layers: LayersIcon,
  "layout-grid": LayoutGridIcon,
  leaf: LeafIcon,
  link: LinkIcon,
  list: ListIcon,
  lock: LockIcon,
  "log-out": LogOutIcon,
  "momiji-mark": MomijiMarkIcon,
  moon: MoonIcon,
  "more-horizontal": MoreHorizontalIcon,
  pencil: PencilIcon,
  plus: PlusIcon,
  "position-ashi": PositionAshiIcon,
  "position-hen": PositionHenIcon,
  "position-inside": PositionInsideIcon,
  "position-kamae": PositionKamaeIcon,
  "position-kanmuri": PositionKanmuriIcon,
  "position-nyou": PositionNyouIcon,
  "position-standalone": PositionStandaloneIcon,
  "position-tare": PositionTareIcon,
  "position-tsukuri": PositionTsukuriIcon,
  "rikusho-borrowing": RikushoBorrowingIcon,
  "rikusho-compound": RikushoCompoundIcon,
  "rikusho-derivative": RikushoDerivativeIcon,
  "rikusho-ideograph": RikushoIdeographIcon,
  "rikusho-phonetic": RikushoPhoneticIcon,
  "rikusho-pictograph": RikushoPictographIcon,
  search: SearchIcon,
  settings: SettingsIcon,
  shield: ShieldIcon,
  sliders: SlidersIcon,
  "sort-asc": ArrowUpNarrowWideIcon,
  "sort-desc": ArrowDownWideShortIcon,
  "squircle-frame": SquircleFrameIcon,
  sun: SunIcon,
  trash: TrashIcon,
  user: UserIcon,
  users: UsersIcon,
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
