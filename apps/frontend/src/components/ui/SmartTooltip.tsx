"use client";

import { useState, useRef, useEffect, ReactNode } from "react";


interface SmartTooltipProps {
    children: ReactNode;
    content: string;
}

export default function SmartTooltip({ children, content }: SmartTooltipProps) {
    const [isVisible, setIsVisible] = useState(false);
    const [style, setStyle] = useState<React.CSSProperties>({});
    const [placement, setPlacement] = useState<'top' | 'bottom' | 'left' | 'right'>('bottom');
    const triggerRef = useRef<HTMLDivElement>(null);

    const updatePosition = () => {
        if (triggerRef.current) {
            const rect = triggerRef.current.getBoundingClientRect();
            const spaceTop = rect.top;
            const spaceBottom = window.innerHeight - rect.bottom;
            const spaceLeft = rect.left;
            const spaceRight = window.innerWidth - rect.right;

            // Tooltip dimensions (still need approx for placement decision, but not for positioning coordinates)
            const tooltipH = 30;
            const tooltipW = 120;
            const gap = 8;

            let newPlacement: 'top' | 'bottom' | 'left' | 'right' = 'bottom';
            let newStyle: React.CSSProperties = {};

            // Priority: Bottom -> Top -> Right -> Left
            // Check Bottom
            if (spaceBottom >= tooltipH + gap) {
                newPlacement = 'bottom';
                newStyle = {
                    top: rect.bottom + gap,
                    left: rect.left + rect.width / 2,
                };
            }
            // Check Top
            else if (spaceTop >= tooltipH + gap) {
                newPlacement = 'top';
                newStyle = {
                    bottom: window.innerHeight - rect.top + gap,
                    left: rect.left + rect.width / 2,
                };
            }
            // Check Right
            else if (spaceRight >= tooltipW + gap) {
                newPlacement = 'right';
                newStyle = {
                    top: rect.top + rect.height / 2,
                    left: rect.right + gap,
                };
            }
            // Check Left
            else if (spaceLeft >= tooltipW + gap) {
                newPlacement = 'left';
                newStyle = {
                    top: rect.top + rect.height / 2,
                    right: window.innerWidth - rect.left + gap,
                };
            }
            // Fallback to Bottom
            else {
                newPlacement = 'bottom';
                newStyle = {
                    top: rect.bottom + gap,
                    left: rect.left + rect.width / 2,
                };
            }

            setStyle(newStyle);
            setPlacement(newPlacement);
        }
    };

    const handleMouseEnter = () => {
        updatePosition();
        setIsVisible(true);
    };

    const getTransformClass = () => {
        switch (placement) {
            case 'top': return '-translate-x-1/2';
            case 'bottom': return '-translate-x-1/2';
            case 'left': return '-translate-y-1/2';
            case 'right': return '-translate-y-1/2';
            default: return '-translate-x-1/2';
        }
    };

    const getArrowClass = () => {
        switch (placement) {
            case 'top':
                return 'left-1/2 -translate-x-1/2 -bottom-1';
            case 'bottom':
                return 'left-1/2 -translate-x-1/2 -top-1';
            case 'left':
                return 'top-1/2 -translate-y-1/2 -right-1';
            case 'right':
                return 'top-1/2 -translate-y-1/2 -left-1';
            default:
                return 'left-1/2 -translate-x-1/2 -top-1';
        }
    };

    return (
        <div
            ref={triggerRef}
            className="relative inline-block"
            onMouseEnter={handleMouseEnter}
            onMouseLeave={() => setIsVisible(false)}
        >
            {children}
            {isVisible && (
                <div
                    className={`fixed z-50 px-3 py-1 bg-black text-white text-xs rounded pointer-events-none whitespace-nowrap transform ${getTransformClass()}`}
                    style={style}
                >
                    {content}
                    {/* Arrow */}
                    <div
                        className={`absolute w-2 h-2 bg-black rotate-45 ${getArrowClass()}`}
                    ></div>
                </div>
            )}
        </div>
    );
}
