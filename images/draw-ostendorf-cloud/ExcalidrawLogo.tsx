// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Replaces packages/excalidraw/components/ExcalidrawLogo.tsx of the upstream
// source. The welcome screen and every other place that shows the logo render
// this component, so the own icon and name reach all of them. rebrand.sh
// copies this file over the upstream one, fills in the product name and puts
// icon.svg next to it as draw-logo.svg.
import type { CSSProperties } from "react";

import logoUrl from "./draw-logo.svg?url";

const PRODUCT_NAME = "__PRODUCT_NAME__";

export type LogoSize = "xs" | "mini" | "small" | "normal" | "large" | "custom";

// Icon edge length in pixels. The text is as tall as the icon.
const ICON_PX: Record<Exclude<LogoSize, "custom">, number> = {
  xs: 16,
  mini: 24,
  small: 40,
  normal: 64,
  large: 96,
};

const pixels = (size: LogoSize) => (size === "custom" ? 40 : ICON_PX[size]);

export const LogoIcon = ({
  size = "small",
  style,
}: {
  size?: LogoSize;
  style?: CSSProperties;
}) => (
  <img
    src={logoUrl}
    alt={PRODUCT_NAME}
    width={pixels(size)}
    height={pixels(size)}
    style={style}
  />
);

export const LogoText = ({
  size = "small",
  style,
}: {
  size?: LogoSize;
  style?: CSSProperties;
}) => (
  <span
    style={{
      fontSize: `${pixels(size) * 0.6}px`,
      lineHeight: 1,
      whiteSpace: "nowrap",
      color: "var(--text-primary-color, currentColor)",
      ...style,
    }}
  >
    {PRODUCT_NAME}
  </span>
);

export const ExcalidrawLogo = ({
  style,
  size = "small",
  withText,
}: {
  style?: CSSProperties;
  size?: LogoSize;
  withText?: boolean;
}) => (
  <div
    className="ExcalidrawLogo"
    style={{
      display: "flex",
      alignItems: "center",
      gap: `${pixels(size) * 0.25}px`,
      ...style,
    }}
  >
    {withText ? (
      <>
        <img
          src={logoUrl}
          alt=""
          width={pixels(size)}
          height={pixels(size)}
        />
        <LogoText size={size} />
      </>
    ) : (
      <LogoIcon size={size} />
    )}
  </div>
);
