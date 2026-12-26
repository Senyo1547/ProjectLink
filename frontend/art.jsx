import React from "react";
export function Mark() {
  return (
    <svg viewBox="0 0 40 40" width="36" height="36" fill="none">
      <rect width="40" height="40" rx="11" fill="#7865fa" />
      <path
        d="M17 23l-2 2a5.5 5.5 0 0 1-8-8l6-6a5.5 5.5 0 0 1 8 0"
        stroke="#fff"
        strokeWidth="3.5"
        strokeLinecap="round"
      />
      <path
        d="M23 17l2-2a5.5 5.5 0 0 1 8 8l-6 6a5.5 5.5 0 0 1-8 0"
        stroke="#c3ffd9"
        strokeWidth="3.5"
        strokeLinecap="round"
      />
      <path
        d="M15 22l10-4"
        stroke="white"
        strokeWidth="3.5"
        strokeLinecap="round"
      />
    </svg>
  );
}
export function Art() {
  return (
    <svg aria-hidden="true" viewBox="0 0 280 144" width="255" className="art">
      <defs>
        <linearGradient id="p" x2="1" y2="1">
          <stop stopColor="#9d91ff" />
          <stop offset="1" stopColor="#5940de" />
        </linearGradient>
        <linearGradient id="s" x2="0" y2="1">
          <stop stopColor="#f9fbff" />
          <stop offset="1" stopColor="#d9ddfb" />
        </linearGradient>
        <pattern id="dots" width="13" height="13" patternUnits="userSpaceOnUse">
          <circle cx="2" cy="2" r=".95" fill="#cfcbe9" />
        </pattern>
      </defs>
      <rect width="280" height="144" fill="url(#dots)" />
      <g
        transform="translate(2 6)"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <path
          d="M66 63C76 -2 194 3 204 66"
          stroke="#9487ed"
          strokeWidth="2"
          fill="none"
          strokeDasharray="4 6"
        />
        <path
          d="M36 103l50-17 46 19-50 18zM152 105l52-20 54 18-60 21z"
          fill="#deddfa"
        />
        <g transform="translate(35 57) skewY(10)">
          <path d="M0 0q0-5 5-5h22l9 8h42q5 0 5 5v44H0z" fill="#5140c7" />
          <rect x="6" y="4" width="68" height="40" rx="3" fill="#c5bffe" />
          <rect x="10" width="65" height="35" rx="3" fill="white" />
          <path d="M0 54l7-39q1-4 5-4h74q4 0 3 5l-7 38z" fill="url(#p)" />
          <path
            d="M33 28l-6 5 5 4m19-9 5 5-6 4m-5-13-7 17"
            fill="none"
            stroke="white"
            strokeWidth="3"
          />
        </g>
        <g transform="translate(168 57) skewY(-12)">
          <rect width="73" height="54" fill="#8286bb" rx="5" />
          <rect x="3" y="1" width="72" height="53" fill="url(#s)" rx="5" />
          <rect x="7" y="6" width="64" height="43" rx="2" fill="#2a2954" />
          <path d="M5 53h70l-17 10h-72z" fill="#acaee1" />
          <path d="M4 52h71L57 60h-71z" fill="url(#s)" />
          <path
            d="M17 18h22m-13 7h29m-29 7h13m-22 7h31"
            stroke="#a89af9"
            strokeWidth="3.4"
          />
          <path d="M45 18h7m-7 14h12" stroke="#81e8c7" strokeWidth="3.4" />
        </g>
        <g transform="translate(135 25)">
          <circle r="22" fill="#eeebff" />
          <circle r="17" fill="#7258eb" />
          <path
            d="M-8 0h16m-6-6 6 6-6 6"
            stroke="white"
            strokeWidth="2.5"
            fill="none"
          />
        </g>
        <circle
          cx="241"
          cy="91"
          r="13"
          fill="#45c7a2"
          stroke="#fafaff"
          strokeWidth="3"
        />
        <path
          d="M236 91l3 3 6-6"
          fill="none"
          stroke="white"
          strokeWidth="2.2"
        />
      </g>
    </svg>
  );
}
export function Orbit() {
  return (
    <svg className="orbit" viewBox="0 0 230 145" aria-hidden="true">
      {Array.from({ length: 14 }, (_, i) => (
        <path
          key={i}
          d={`M-10 ${20 + i * 6} C70 ${5 + i * 9} 119 ${190 - i * 6} 251 ${43 - i * 4}`}
          fill="none"
          stroke={i === 7 ? "#9688ff" : "#524981"}
          strokeWidth=".9"
          opacity=".65"
        />
      ))}
    </svg>
  );
}
