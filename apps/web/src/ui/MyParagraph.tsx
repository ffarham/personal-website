import React from "react";
import { Paragraph } from "../types/content";

type MyParagraphProps = {
    index: number;
    paragraph: Paragraph;
};

function MyParagraph( props: MyParagraphProps ) {
    const { index, paragraph } = props;
    
    return (
        <p className="text-xs md:text-sm"> 
            {paragraph.content.map((value, index) => {
                if (!value.link) {
                    return value.text === "\n" ? <br key={index} /> : <React.Fragment key={index}>{value.text}</React.Fragment>;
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