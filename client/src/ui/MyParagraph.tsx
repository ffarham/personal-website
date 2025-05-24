import React, { Dispatch, SetStateAction, useEffect, useState } from "react";
import { Paragraph } from "../types/content";
// import { areEmbeddingsSimilar } from "../services/EmbeddingService";

type MyParagraphProps = {
    index: number;
    paragraph: Paragraph;
    searchEmb: number[];
    setHiddenParagraphsArr: Dispatch<SetStateAction<boolean[]>>;
};

function MyParagraph( props: MyParagraphProps ) {
    const { index, paragraph, searchEmb, setHiddenParagraphsArr } = props;

    const [isParagraphHidden, setIsParagraphHidden] = useState(false);

    // useEffect(() => {
    //     if (searchEmb?.length > 0 && !areEmbeddingsSimilar(searchEmb, paragraph?.embedding)) {
    //         setIsParagraphHidden(true);
    //         setHiddenParagraphsArr(prevArr => {
    //             const newArr = [...prevArr];
    //             newArr[index] = true;
    //             return newArr;
    //         });
    //     } else {
    //         // edge cases:
    //         // - search embedding length is 0
    //         // - changes in embedding similarity
    //         setIsParagraphHidden(false);
    //         setHiddenParagraphsArr(prevArr => {
    //             const newArr = [...prevArr];
    //             newArr[index] = false;
    //             return newArr;
    //         });
    //     }
    // }, [searchEmb]);
    
    return (
        <p hidden={isParagraphHidden} className="text-xs md:text-sm"> 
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