import React from "react";
import { Paragraph } from "../types/content";

function MyParagraph( props: Paragraph ) {
    return (
        <p className="text-xs md:text-sm"> 
            {props.content.map((value, index) => {
                if (typeof value === 'string') {
                    return value === "\n" ? <br key={index} /> : <React.Fragment key={index}>{value}</React.Fragment>;
                } else {
                    return (
                        <a
                            key={index}
                            href={value.link} 
                            target="_blank" 
                            rel="noopener noreferrer"
                        >
                            {value.text}
                        </a>
                    );
                }
            })}
        </p>
    );
};

export default MyParagraph;