import "./Icon.css";
import type { SVGProps } from "react";
import AlertIcon from "../../icons/alert.svg?react";
import ArchitectureLoopIcon from "../../icons/architecture-loop.svg?react";
import CheckIcon from "../../icons/check.svg?react";
import CloseIcon from "../../icons/close.svg?react";
import DbIcon from "../../icons/db.svg?react";
import LayersIcon from "../../icons/layers.svg?react";
import LeafIcon from "../../icons/leaf.svg?react";
import MomijiMarkIcon from "../../icons/momiji-mark.svg?react";
import MoonIcon from "../../icons/moon.svg?react";
import SunIcon from "../../icons/sun.svg?react";
import TrashIcon from "../../icons/trash.svg?react";

const ICONS = {
  alert: AlertIcon,
  "architecture-loop": ArchitectureLoopIcon,
  check: CheckIcon,
  close: CloseIcon,
  db: DbIcon,
  layers: LayersIcon,
  leaf: LeafIcon,
  "momiji-mark": MomijiMarkIcon,
  moon: MoonIcon,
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
