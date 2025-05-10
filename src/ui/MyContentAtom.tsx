import React from "react";
import { ContentAtom } from "../types/content";
import MyParagraph from "./MyParagraph";

function MyContentAtom( props: ContentAtom) {

    return (
        <div className="flex flex-col gap-y-1">
            <p className="text-xs md:text-sm font-semibold">{ props?.heading }</p>
            {props?.paragraphs?.map((paragraph, index) => <MyParagraph key={index} {...paragraph} />)}
        </div>
    );
};

export default MyContentAtom;